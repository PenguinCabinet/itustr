package nostr

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"
	_ "time/tzdata"

	gonostr "github.com/nbd-wtf/go-nostr"
	"github.com/nbd-wtf/go-nostr/nip19"
	"itustr/pkg/models"
)

const KindDateEvent = 31922
const KindCalendar = 31924
const ProtocolNIP52 = "nip52"

func calendarKind(kind int) bool {
	return kind == KindDateEvent || kind == KindSchedulePoll || kind == KindCalendar
}
func tagValue(ev *gonostr.Event, name string) string {
	for _, t := range ev.Tags {
		if len(t) > 1 && t[0] == name {
			return t[1]
		}
	}
	return ""
}
func eventAddress(ev *gonostr.Event) string {
	return fmt.Sprintf("%d:%s:%s", ev.Kind, ev.PubKey, tagValue(ev, "d"))
}
func splitAddress(a string) (gonostr.Filter, error) {
	parts := strings.SplitN(a, ":", 3)
	if len(parts) != 3 || !gonostr.IsValidPublicKey(parts[1]) || parts[2] == "" || len(parts[2]) > 128 {
		return gonostr.Filter{}, errors.New("イベント座標が不正です")
	}
	kind, err := strconv.Atoi(parts[0])
	if err != nil || (kind != KindDateEvent && kind != KindSchedulePoll) {
		return gonostr.Filter{}, errors.New("カレンダーの参照先が日時イベントではありません")
	}
	return gonostr.Filter{Kinds: []int{kind}, Authors: []string{parts[1]}, Tags: gonostr.TagMap{"d": []string{parts[2]}}, Limit: 1}, nil
}
func freshID() (string, error) {
	b := make([]byte, 16)
	_, err := rand.Read(b)
	return hex.EncodeToString(b), err
}

func slotTimeTags(slot models.CandidateSlot) (gonostr.Tags, error) {
	tags := gonostr.Tags{}
	if slot.StartDate != "" || slot.Kind == KindDateEvent {
		start, err := time.Parse("2006-01-02", slot.StartDate)
		if err != nil {
			return nil, errors.New("終日候補の開始日が不正です")
		}
		tags = append(tags, gonostr.Tag{"start", slot.StartDate})
		if slot.EndDate != "" {
			end, err := time.Parse("2006-01-02", slot.EndDate)
			if err != nil || !end.After(start) {
				return nil, errors.New("終了日は開始日より後の日付を指定してください（終了日を含みません）")
			}
			tags = append(tags, gonostr.Tag{"end", slot.EndDate})
		}
		return tags, nil
	}
	if slot.Start <= 0 || slot.Start > 253402300799 || (slot.End != 0 && (slot.End <= slot.Start || slot.End-slot.Start > 366*86400)) {
		return nil, errors.New("候補の開始・終了日時が不正です")
	}
	tags = append(tags, gonostr.Tag{"start", strconv.FormatInt(slot.Start, 10)})
	if slot.End != 0 {
		tags = append(tags, gonostr.Tag{"end", strconv.FormatInt(slot.End, 10)})
	}
	if slot.TimeZone != "" {
		if _, err := time.LoadLocation(slot.TimeZone); err != nil {
			return nil, errors.New("タイムゾーンが不正です")
		}
		tags = append(tags, gonostr.Tag{"start_tzid", slot.TimeZone})
	}
	last := slot.Start
	if slot.End > slot.Start {
		last = slot.End - 1
	}
	for day := slot.Start / 86400; day <= last/86400; day++ {
		tags = append(tags, gonostr.Tag{"D", strconv.FormatInt(day, 10)})
	}
	return tags, nil
}

func parseCalendarSlot(ev *gonostr.Event) (models.CandidateSlot, error) {
	slot := models.CandidateSlot{}
	if ev.Kind != KindDateEvent && ev.Kind != KindSchedulePoll {
		return slot, errors.New("日時イベントではありません")
	}
	if err := validEvent(ev, ev.Kind); err != nil {
		return slot, err
	}
	d, err := oneTag(ev, "d")
	if err != nil || len(d) > 128 {
		return slot, errors.New("日時イベントのdタグが不正です")
	}
	title := tagValue(ev, "title")
	if title == "" {
		title = tagValue(ev, "name")
	}
	if title == "" || len(title) > 300 {
		return slot, errors.New("日時イベントのタイトルがありません")
	}
	start, err := oneTag(ev, "start")
	if err != nil {
		return slot, err
	}
	slot = models.CandidateSlot{Kind: ev.Kind, ID: eventAddress(ev), Address: eventAddress(ev), EventID: ev.ID, Author: ev.PubKey, Description: ev.Content, TimeZone: tagValue(ev, "start_tzid")}
	if ev.Kind == KindDateEvent {
		slot.StartDate = start
		slot.EndDate = tagValue(ev, "end")
	} else {
		slot.Start, err = strconv.ParseInt(start, 10, 64)
		if err != nil {
			return slot, err
		}
		if end := tagValue(ev, "end"); end != "" {
			slot.End, err = strconv.ParseInt(end, 10, 64)
			if err != nil {
				return slot, err
			}
		}
	}
	if _, err := slotTimeTags(slot); err != nil {
		return slot, err
	}
	// Readers tolerate missing D tags from older NIP-52 implementations.
	if slot.StartDate != "" {
		slot.Label = slot.StartDate + " 終日"
		if slot.EndDate != "" {
			slot.Label += " ～ " + slot.EndDate + "（終了日を含まない）"
		}
	} else {
		zone := time.UTC
		if slot.TimeZone != "" {
			zone, _ = time.LoadLocation(slot.TimeZone)
		}
		slot.Label = time.Unix(slot.Start, 0).In(zone).Format("2006/01/02 15:04")
		if slot.End != 0 {
			slot.Label += " ～ " + time.Unix(slot.End, 0).In(zone).Format("2006/01/02 15:04")
		}
		if slot.TimeZone != "" {
			slot.Label += " " + slot.TimeZone
		} else {
			slot.Label += " UTC"
		}
	}
	return slot, nil
}

// A public poll is a standard NIP-52 calendar containing candidate events.
func (c *Client) publishCalendar(ctx context.Context, secret, hostName string, req models.CreateScheduleRequest) (*models.Schedule, error) {
	if !validSecret(secret) {
		return nil, errors.New("秘密鍵が不正です")
	}
	if err := validateSchedule(models.Schedule{Title: req.Title, Description: req.Description, Location: req.Location, Slots: req.Slots}); err != nil {
		return nil, err
	}
	id, err := freshID()
	if err != nil {
		return nil, err
	}
	pub, _ := gonostr.GetPublicKey(secret)
	root := gonostr.Event{Kind: KindCalendar, CreatedAt: gonostr.Now(), Content: req.Description, Tags: gonostr.Tags{{"d", id}, {"title", req.Title}, {"location", req.Location}, {"t", "itustr"}, {"t", "scheduling-poll"}, {"itustr-host-name", hostName}}}
	rootAddress := fmt.Sprintf("%d:%s:%s", KindCalendar, pub, id)
	events := []gonostr.Event{}
	slots := []models.CandidateSlot{}
	for _, input := range req.Slots {
		tags, err := slotTimeTags(input)
		if err != nil {
			return nil, err
		}
		slotID, err := freshID()
		if err != nil {
			return nil, err
		}
		kind := KindSchedulePoll
		if input.StartDate != "" || input.Kind == KindDateEvent {
			kind = KindDateEvent
		}
		tags = append(tags, gonostr.Tag{"d", slotID}, gonostr.Tag{"title", req.Title}, gonostr.Tag{"location", req.Location}, gonostr.Tag{"a", rootAddress}, gonostr.Tag{"t", "scheduling-candidate"})
		description := req.Description
		if input.Description != "" {
			description += "\n" + input.Description
		}
		ev := gonostr.Event{Kind: kind, CreatedAt: root.CreatedAt, Tags: tags, Content: description}
		if err := ev.Sign(secret); err != nil {
			return nil, err
		}
		slot, err := parseCalendarSlot(&ev)
		if err != nil {
			return nil, err
		}
		slots = append(slots, slot)
		events = append(events, ev)
		root.Tags = append(root.Tags, gonostr.Tag{"a", slot.Address})
	}
	if err := root.Sign(secret); err != nil {
		return nil, err
	}
	events = append(events, root) // Publish the calendar only after its candidates.
	relays, err := c.publishBundle(ctx, events, req.Relays)
	if err != nil {
		return nil, err
	}
	npub, _ := nip19.EncodePublicKey(pub)
	nevent, _ := nip19.EncodeEvent(root.ID, relays, pub)
	naddr, _ := nip19.EncodeEntity(pub, KindCalendar, id, relays)
	return &models.Schedule{Kind: KindCalendar, Protocol: ProtocolNIP52, PollID: id, EventID: root.ID, Nevent: nevent, Naddr: naddr, HostPubKey: pub, HostNpub: npub, HostName: hostName, Title: req.Title, Description: req.Description, Location: req.Location, Slots: slots, TargetPubKeys: []string{}, CreatedAt: int64(root.CreatedAt), Relays: relays}, nil
}

func (c *Client) publishBundle(ctx context.Context, events []gonostr.Event, urls []string) ([]string, error) {
	urls, err := ValidateRelays(urls)
	if err != nil {
		return nil, err
	}
	var mu sync.Mutex
	var wg sync.WaitGroup
	accepted := []string{}
	for _, url := range urls {
		wg.Add(1)
		go func(url string) {
			defer wg.Done()
			deadline, cancel := context.WithTimeout(ctx, 30*time.Second)
			defer cancel()
			relay, err := connectRelay(deadline, url)
			if err != nil {
				return
			}
			defer relay.Close()
			for _, ev := range events {
				if err := relay.Publish(deadline, ev); err != nil {
					return
				}
			}
			mu.Lock()
			accepted = append(accepted, url)
			mu.Unlock()
		}(url)
	}
	wg.Wait()
	if len(accepted) == 0 {
		return nil, errors.New("全イベントを受理したリレーがありません。一部は送信済みの可能性があります。接続を確認して再送してください")
	}
	return accepted, nil
}

func decodeNIP52(ctx context.Context, ev *gonostr.Event, relays []string) (*models.Schedule, int, error) {
	if err := validEvent(ev, ev.Kind); err != nil {
		return nil, 0, err
	}
	id, err := oneTag(ev, "d")
	if err != nil {
		return nil, 0, err
	}
	title := tagValue(ev, "title")
	if title == "" {
		title = tagValue(ev, "name")
	}
	if title == "" {
		return nil, 0, errors.New("タイトルがありません")
	}
	npub, _ := nip19.EncodePublicKey(ev.PubKey)
	nevent, _ := nip19.EncodeEvent(ev.ID, relays, ev.PubKey)
	naddr, _ := nip19.EncodeEntity(ev.PubKey, ev.Kind, id, relays)
	s := &models.Schedule{Kind: ev.Kind, Protocol: ProtocolNIP52, PollID: id, EventID: ev.ID, Nevent: nevent, Naddr: naddr, HostPubKey: ev.PubKey, HostNpub: npub, HostName: tagValue(ev, "itustr-host-name"), Title: title, Description: ev.Content, Location: tagValue(ev, "location"), TargetPubKeys: []string{}, CreatedAt: int64(ev.CreatedAt), Relays: relays}
	if s.HostName == "" {
		s.HostName = npub
	}
	if ev.Kind != KindCalendar {
		slot, err := parseCalendarSlot(ev)
		s.Slots = []models.CandidateSlot{slot}
		return s, len(relays), err
	}
	addresses := []string{}
	filters := []gonostr.Filter{}
	seen := map[string]bool{}
	for _, tag := range ev.Tags {
		if len(tag) > 1 && tag[0] == "a" && !seen[tag[1]] {
			f, err := splitAddress(tag[1])
			if err != nil {
				return nil, 0, err
			}
			seen[tag[1]] = true
			addresses = append(addresses, tag[1])
			filters = append(filters, f)
		}
	}
	if len(filters) == 0 || len(filters) > 64 {
		return nil, 0, errors.New("カレンダーの候補数は1〜64件にしてください")
	}
	timeout, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()
	candidates, responders, err := queryRelays(timeout, relays, filters)
	if err != nil {
		return nil, responders, err
	}
	latest := map[string]*gonostr.Event{}
	for _, candidate := range candidates {
		address := eventAddress(candidate)
		if !seen[address] {
			continue
		}
		old := latest[address]
		if old == nil || newer(int64(candidate.CreatedAt), candidate.ID, int64(old.CreatedAt), old.ID) {
			latest[address] = candidate
		}
	}
	for _, address := range addresses {
		candidate := latest[address]
		if candidate == nil {
			return nil, responders, errors.New("一部の候補を取得できませんでした。欠けた候補のまま集計せず、再取得してください")
		}
		slot, err := parseCalendarSlot(candidate)
		if err != nil {
			return nil, responders, err
		}
		s.Slots = append(s.Slots, slot)
	}
	return s, responders, nil
}

func parseRSVP(ev *gonostr.Event, s models.Schedule) (*models.ParticipantVote, error) {
	if err := validEvent(ev, KindScheduleVote); err != nil {
		return nil, err
	}
	if _, err := oneTag(ev, "d"); err != nil {
		return nil, err
	}
	address, err := oneTag(ev, "a")
	if err != nil {
		return nil, err
	}
	var slot *models.CandidateSlot
	for i := range s.Slots {
		if s.Slots[i].Address == address {
			slot = &s.Slots[i]
			break
		}
	}
	if slot == nil {
		return nil, errors.New("RSVPの回答先がこの候補一覧にありません")
	}
	for _, tag := range ev.Tags {
		if len(tag) > 0 && tag[0] == "e" && (len(tag) < 2 || tag[1] != slot.EventID) {
			return nil, errors.New("RSVPの日程版が一致しません")
		}
	}
	status, err := oneTag(ev, "status")
	if err != nil {
		return nil, err
	}
	answer := map[string]string{"accepted": "yes", "tentative": "maybe", "declined": "no"}[status]
	if answer == "" || len(ev.Content) > 2000 {
		return nil, errors.New("RSVPの内容が不正です")
	}
	npub, _ := nip19.EncodePublicKey(ev.PubKey)
	name := tagValue(ev, "itustr-participant-name")
	if name == "" {
		name = npub
	}
	if len(name) > 100 {
		return nil, errors.New("回答者名が長すぎます")
	}
	return &models.ParticipantVote{PubKey: ev.PubKey, Npub: npub, ParticipantName: name, HostPubKey: s.HostPubKey, PollID: s.PollID, EventID: ev.ID, CreatedAt: int64(ev.CreatedAt), UpdatedAt: int64(ev.CreatedAt), Comment: ev.Content, Answers: map[string]string{slot.ID: answer}, AnswerVersions: map[string]models.AnswerVersion{slot.ID: {ReferenceEventID: slot.EventID, EventID: ev.ID, CreatedAt: int64(ev.CreatedAt), Comment: ev.Content}}}, nil
}

func (c *Client) publishRSVPs(ctx context.Context, secret string, req models.SubmitVoteRequest, s models.Schedule) (*models.ParticipantVote, error) {
	if !validSecret(secret) {
		return nil, errors.New("秘密鍵が不正です")
	}
	if req.PollID != s.PollID || req.PollEventID != s.EventID || req.HostPubKey != s.HostPubKey || len(req.Answers) == 0 {
		return nil, errors.New("回答先または回答内容が不正です")
	}
	if len(req.ParticipantName) > 100 || len(req.Comment) > 2000 {
		return nil, errors.New("回答の名前・コメントが長すぎます")
	}
	pub, _ := gonostr.GetPublicKey(secret)
	now, err := c.nextVoteTime(pub, s)
	if err != nil {
		return nil, err
	}
	events := []gonostr.Event{}
	var merged *models.ParticipantVote
	count := 0
	for _, slot := range s.Slots {
		answer, ok := req.Answers[slot.ID]
		if !ok {
			continue
		}
		count++
		status := map[string]string{"yes": "accepted", "maybe": "tentative", "no": "declined"}[answer]
		if status == "" {
			return nil, errors.New("回答値が不正です")
		}
		digest := sha256.Sum256([]byte(pub + ":" + slot.Address))
		ev := gonostr.Event{Kind: KindScheduleVote, CreatedAt: gonostr.Timestamp(now), Content: req.Comment, Tags: gonostr.Tags{{"d", hex.EncodeToString(digest[:])}, {"a", slot.Address}, {"e", slot.EventID}, {"p", slot.Author}, {"status", status}, {"itustr-participant-name", req.ParticipantName}}}
		if err := ev.Sign(secret); err != nil {
			return nil, err
		}
		vote, err := parseRSVP(&ev, s)
		if err != nil {
			return nil, err
		}
		merged, _ = mergeParticipantVote(merged, *vote)
		events = append(events, ev)
	}
	if count != len(req.Answers) {
		return nil, errors.New("日程にない候補が含まれています")
	}
	published, err := c.publishBundle(ctx, events, s.Relays)
	if err != nil {
		return nil, err
	}
	merged.PublishedRelays = published
	return merged, nil
}

func voteFiltersFor(s models.Schedule) []gonostr.Filter {
	if s.Protocol == ProtocolNIP52 {
		filters := []gonostr.Filter{}
		for _, slot := range s.Slots {
			filters = append(filters, gonostr.Filter{Kinds: []int{KindScheduleVote}, Tags: gonostr.TagMap{"a": []string{slot.Address}}, Limit: 2000})
		}
		return filters
	}
	f := gonostr.Filter{Kinds: []int{KindScheduleVote}, Tags: gonostr.TagMap{"a": []string{coordinate(s)}}, Limit: 2000}
	if len(s.TargetPubKeys) > 0 {
		f.Authors = append(append([]string{}, s.TargetPubKeys...), s.HostPubKey)
	}
	return []gonostr.Filter{f}
}

func mergeParticipantVote(old *models.ParticipantVote, incoming models.ParticipantVote) (*models.ParticipantVote, bool) {
	if old == nil {
		return &incoming, true
	}
	if len(incoming.AnswerVersions) == 0 {
		if newer(incoming.CreatedAt, incoming.EventID, old.CreatedAt, old.EventID) {
			return &incoming, true
		}
		return old, false
	}
	result := *old
	result.Answers = map[string]string{}
	result.AnswerVersions = map[string]models.AnswerVersion{}
	for k, v := range old.Answers {
		result.Answers[k] = v
	}
	for k, v := range old.AnswerVersions {
		result.AnswerVersions[k] = v
	}
	changed := false
	for k, v := range incoming.AnswerVersions {
		previous, ok := result.AnswerVersions[k]
		if !ok || newer(v.CreatedAt, v.EventID, previous.CreatedAt, previous.EventID) {
			result.AnswerVersions[k] = v
			result.Answers[k] = incoming.Answers[k]
			changed = true
		}
	}
	if !changed {
		return old, false
	}
	if newer(incoming.CreatedAt, incoming.EventID, old.CreatedAt, old.EventID) {
		result.EventID = incoming.EventID
		result.CreatedAt = incoming.CreatedAt
		result.UpdatedAt = incoming.UpdatedAt
		result.ParticipantName = incoming.ParticipantName
		result.Comment = incoming.Comment
	}
	return &result, true
}
