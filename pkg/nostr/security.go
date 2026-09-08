package nostr

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net/url"
	"sort"
	"strings"
	"sync"
	"time"

	gonostr "github.com/nbd-wtf/go-nostr"
	"github.com/nbd-wtf/go-nostr/nip19"
	"github.com/nbd-wtf/go-nostr/nip44"
	"itustr/pkg/models"
)

const maxContent = 2 * 1024 * 1024

func validSecret(secret string) bool {
	b, err := hex.DecodeString(secret)
	if err != nil || len(b) != 32 {
		return false
	}
	n, _ := new(big.Int).SetString("FFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFEBAAEDCE6AF48A03BBFD25E8CD0364141", 16)
	k := new(big.Int).SetBytes(b)
	return k.Sign() > 0 && k.Cmp(n) < 0
}

// An application envelope using NIP-44 v2 for each authorized recipient.
// Public keys, event coordinates and timestamps remain public metadata.
type privateEnvelope struct {
	Version    string            `json:"encryption"`
	Recipients map[string]string `json:"recipients"`
}

func NormalizePubkeys(keys []string) ([]string, error) {
	if len(keys) > 32 {
		return nil, errors.New("招待者は32人までです")
	}
	seen := map[string]bool{}
	result := []string{}
	for _, key := range keys {
		key = strings.TrimSpace(key)
		if strings.HasPrefix(key, "npub1") {
			prefix, value, err := nip19.Decode(key)
			if err != nil || prefix != "npub" {
				return nil, errors.New("公開鍵が不正です")
			}
			key, _ = value.(string)
		}
		key = strings.ToLower(key)
		if !gonostr.IsValidPublicKey(key) {
			return nil, errors.New("公開鍵が不正です")
		}
		if !seen[key] {
			result = append(result, key)
			seen[key] = true
		}
	}
	sort.Strings(result)
	return result, nil
}

func ValidateRelays(relays []string) ([]string, error) {
	if len(relays) > 16 {
		return nil, errors.New("リレーは16件までです")
	}
	result := []string{}
	seen := map[string]bool{}
	for _, r := range relays {
		u, err := url.Parse(strings.TrimSpace(r))
		if err != nil || u.Scheme != "wss" || u.Hostname() == "" || u.User != nil || u.Fragment != "" {
			return nil, errors.New("リレーには認証情報を含まない wss:// URLを指定してください")
		}
		r = u.String()
		if !seen[r] {
			result = append(result, r)
			seen[r] = true
		}
	}
	if len(result) == 0 {
		return nil, errors.New("有効なリレーがありません")
	}
	return result, nil
}

func validEvent(ev *gonostr.Event, kind int) error {
	if ev == nil || ev.Kind != kind || len(ev.Content) > maxContent || len(ev.Tags) > 512 || int64(ev.CreatedAt) > time.Now().Unix()+120 {
		return errors.New("不正なイベントです")
	}
	if !ev.CheckID() {
		return errors.New("イベントIDが内容と一致しません")
	}
	ok, err := ev.CheckSignature()
	if err != nil || !ok {
		return errors.New("署名が不正です")
	}
	return nil
}

func oneTag(ev *gonostr.Event, name string) (string, error) {
	value := ""
	count := 0
	for _, tag := range ev.Tags {
		if len(tag) > 0 && tag[0] == name {
			if len(tag) < 2 {
				return "", errors.New("不正なタグです")
			}
			count++
			value = tag[1]
		}
	}
	if count != 1 || value == "" {
		return "", fmt.Errorf("%sタグは1つ必要です", name)
	}
	return value, nil
}

func coordinate(s models.Schedule) string {
	kind := s.Kind
	if kind == 0 {
		kind = KindSchedulePoll
	}
	return fmt.Sprintf("%d:%s:%s", kind, s.HostPubKey, s.PollID)
}
func allowed(s models.Schedule, pub string) bool {
	if len(s.TargetPubKeys) == 0 || s.HostPubKey == pub {
		return true
	}
	for _, p := range s.TargetPubKeys {
		if p == pub {
			return true
		}
	}
	return false
}

func seal(content, secret string, recipients []string) (string, error) {
	if len(content) > 24000 {
		return "", errors.New("本文が大きすぎます")
	}
	env := privateEnvelope{Version: "itustr-nip44-v1", Recipients: map[string]string{}}
	for _, p := range recipients {
		key, err := nip44.GenerateConversationKey(p, secret)
		if err != nil {
			return "", err
		}
		encrypted, err := nip44.Encrypt(content, key)
		if err != nil {
			return "", err
		}
		env.Recipients[p] = encrypted
	}
	bytes, err := json.Marshal(env)
	return string(bytes), err
}

func openContent(ev *gonostr.Event, secret string) (string, bool, error) {
	var env privateEnvelope
	if err := json.Unmarshal([]byte(ev.Content), &env); err != nil {
		return "", false, err
	}
	if env.Version == "" {
		return ev.Content, false, nil
	}
	if env.Version != "itustr-nip44-v1" {
		return "", true, errors.New("未対応の暗号化形式です")
	}
	if !validSecret(secret) {
		return "", true, errors.New("復号用の秘密鍵が不正です")
	}
	pub, err := gonostr.GetPublicKey(secret)
	if err != nil {
		return "", true, err
	}
	ciphertext, ok := env.Recipients[pub]
	if !ok {
		return "", true, errors.New("この日程を復号できる招待鍵がありません")
	}
	key, err := nip44.GenerateConversationKey(ev.PubKey, secret)
	if err != nil {
		return "", true, err
	}
	plain, err := nip44.Decrypt(ciphertext, key)
	return plain, true, err
}

func validateSchedule(s models.Schedule) error {
	if s.Title == "" || len(s.Title) > 300 || len(s.Description) > 8000 || len(s.Location) > 2000 || len(s.Slots) == 0 || len(s.Slots) > 64 {
		return errors.New("日程のタイトル・本文・候補数が不正です")
	}
	seen := map[string]bool{}
	for _, slot := range s.Slots {
		if slot.ID == "" || len(slot.ID) > 128 || seen[slot.ID] || slot.Label == "" || len(slot.Label) > 300 || len(slot.Description) > 1000 {
			return errors.New("候補日時が不正です")
		}
		seen[slot.ID] = true
	}
	return nil
}

func decodeSchedule(ev *gonostr.Event, relays []string, secret string) (*models.Schedule, error) {
	if err := validEvent(ev, KindSchedulePoll); err != nil {
		return nil, err
	}
	if _, err := oneTag(ev, "d"); err != nil {
		return nil, err
	}
	content, encrypted, err := openContent(ev, secret)
	if err != nil {
		return nil, err
	}
	copy := *ev
	copy.Content = content
	s, err := ParseScheduleEvent(&copy, relays)
	if err != nil {
		return nil, err
	}
	s.Encrypted = encrypted
	s.Kind = ev.Kind
	s.Protocol = "itustr-legacy"
	if encrypted {
		s.Protocol = "itustr-private-v1"
	}
	s.TargetPubKeys, err = NormalizePubkeys(s.TargetPubKeys)
	if err != nil {
		return nil, err
	}
	if encrypted && len(s.TargetPubKeys) == 0 {
		return nil, errors.New("暗号化日程の招待者がありません")
	}
	pub, _ := gonostr.GetPublicKey(secret)
	if encrypted && !allowed(*s, pub) {
		return nil, errors.New("招待されていません")
	}
	return s, validateSchedule(*s)
}

func parseAuthorizedVote(ev *gonostr.Event, s models.Schedule, secret string) (*models.ParticipantVote, error) {
	if s.Protocol == ProtocolNIP52 {
		return parseRSVP(ev, s)
	}
	if err := validEvent(ev, KindScheduleVote); err != nil {
		return nil, err
	}
	address, err := oneTag(ev, "a")
	if err != nil || address != coordinate(s) {
		return nil, errors.New("回答先が一致しません")
	}
	if _, err = oneTag(ev, "d"); err != nil {
		return nil, err
	}
	for _, tag := range ev.Tags {
		if len(tag) > 0 && tag[0] == "e" && (len(tag) < 2 || tag[1] != s.EventID) {
			return nil, errors.New("日程の版が一致しません")
		}
	}
	if !allowed(s, ev.PubKey) {
		return nil, errors.New("招待されていない回答者です")
	}
	content, encrypted, err := openContent(ev, secret)
	if err != nil {
		return nil, err
	}
	if encrypted != s.Encrypted {
		return nil, errors.New("回答の公開範囲が日程と一致しません")
	}
	var payload VoteContentPayload
	if err := json.Unmarshal([]byte(content), &payload); err != nil {
		return nil, err
	}
	if payload.PollID != s.PollID || strings.TrimSpace(payload.ParticipantName) == "" || len(payload.ParticipantName) > 100 || len(payload.Comment) > 2000 {
		return nil, errors.New("回答内容が不正です")
	}
	slots := map[string]bool{}
	for _, slot := range s.Slots {
		slots[slot.ID] = true
	}
	if len(payload.Answers) == 0 {
		return nil, errors.New("回答がありません")
	}
	for id, answer := range payload.Answers {
		if !slots[id] || (answer != "yes" && answer != "maybe" && answer != "no") {
			return nil, errors.New("回答の候補または値が不正です")
		}
	}
	copy := *ev
	copy.Content = content
	vote, err := ParseVoteEvent(&copy, s.PollID)
	if err == nil {
		vote.HostPubKey = s.HostPubKey
	}
	return vote, err
}

func newer(at int64, id string, previousAt int64, previousID string) bool {
	return at > previousAt || (at == previousAt && id < previousID)
}

// Each relay is bounded independently; report only acknowledged destinations.
func (c *Client) publish(ctx context.Context, ev gonostr.Event, relays []string) ([]string, error) {
	relays, err := ValidateRelays(relays)
	if err != nil {
		return nil, err
	}
	var wg sync.WaitGroup
	var mu sync.Mutex
	succeeded := []string{}
	for _, r := range relays {
		wg.Add(1)
		go func(r string) {
			defer wg.Done()
			timeout, cancel := context.WithTimeout(ctx, 6*time.Second)
			defer cancel()
			// The deadline bounds connection establishment and acknowledgement.
			relay, err := connectRelay(timeout, r)
			if err != nil {
				return
			}
			defer relay.Close()
			if err = relay.Publish(timeout, ev); err == nil {
				mu.Lock()
				succeeded = append(succeeded, r)
				mu.Unlock()
			}
		}(r)
	}
	wg.Wait()
	sort.Strings(succeeded)
	if len(succeeded) == 0 {
		return nil, errors.New("どのリレーも受理しませんでした。接続設定を確認して再送してください")
	}
	return succeeded, nil
}

func validHexID(value string) bool {
	b, err := hex.DecodeString(value)
	return err == nil && len(b) == 32 && value == strings.ToLower(value)
}

func optionalAuthor(pub string) []string {
	if pub == "" {
		return nil
	}
	return []string{pub}
}

func (c *Client) nextVoteTime(pub string, s models.Schedule) (int64, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	key := pub + ":" + coordinate(s)
	now := time.Now().Unix()
	next := now
	if next <= c.voteTimes[key] {
		next = c.voteTimes[key] + 1
	}
	if next > now+120 {
		return 0, errors.New("短時間に回答を更新しすぎています。少し待って再送してください")
	}
	c.voteTimes[key] = next
	return next, nil
}

func (c *Client) rememberVote(v models.ParticipantVote, s models.Schedule) {
	c.mu.Lock()
	defer c.mu.Unlock()
	key := v.PubKey + ":" + coordinate(s)
	if v.CreatedAt > c.voteTimes[key] {
		c.voteTimes[key] = v.CreatedAt
	}
}
