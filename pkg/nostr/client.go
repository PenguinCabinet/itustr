package nostr

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	gonostr "github.com/nbd-wtf/go-nostr"
	"github.com/nbd-wtf/go-nostr/nip19"

	"itustr/pkg/models"
)

const (
	KindSchedulePoll = 31923
	KindScheduleVote = 31925
	KindProfile      = 0
)

type PollContentPayload struct {
	Title         string                 `json:"title"`
	Description   string                 `json:"description"`
	Location      string                 `json:"location"`
	Deadline      int64                  `json:"deadline,omitempty"`
	Slots         []models.CandidateSlot `json:"slots"`
	TargetPubKeys []string               `json:"targetPubkeys,omitempty"`
	HostName      string                 `json:"hostName,omitempty"`
	CreatedAt     int64                  `json:"createdAt"`
}

type VoteContentPayload struct {
	PollID          string            `json:"pollId"`
	ParticipantName string            `json:"participantName"`
	Answers         map[string]string `json:"answers"`
	Comment         string            `json:"comment"`
	UpdatedAt       int64             `json:"updatedAt"`
}

type Client struct {
	subCancels map[string]context.CancelFunc
	voteTimes  map[string]int64
	mu         sync.Mutex
}

func NewClient() *Client {
	return &Client{
		subCancels: make(map[string]context.CancelFunc),
		voteTimes:  make(map[string]int64),
	}
}

// GenerateKeypair creates a new private/public keypair and returns AccountInfo
func GenerateKeypair() (*models.AccountInfo, error) {
	secKey := gonostr.GeneratePrivateKey()
	if !validSecret(secKey) {
		return nil, errors.New("秘密鍵の範囲が不正です")
	}
	pubKey, err := gonostr.GetPublicKey(secKey)
	if err != nil {
		return nil, fmt.Errorf("failed to get public key: %w", err)
	}

	nsec, err := nip19.EncodePrivateKey(secKey)
	if err != nil {
		return nil, fmt.Errorf("failed to encode nsec: %w", err)
	}

	npub, err := nip19.EncodePublicKey(pubKey)
	if err != nil {
		return nil, fmt.Errorf("failed to encode npub: %w", err)
	}

	return &models.AccountInfo{
		PubKey: pubKey,
		Npub:   npub,
		SecKey: secKey,
		Nsec:   nsec,
		Name:   "Nostr User",
	}, nil
}

// ImportPrivateKey accepts nsec or hex private key and derives public key and npub
func ImportPrivateKey(input string) (*models.AccountInfo, error) {
	input = strings.TrimSpace(input)
	var secKey string

	if strings.HasPrefix(input, "nsec1") {
		prefix, decoded, err := nip19.Decode(input)
		if err != nil || prefix != "nsec" {
			return nil, fmt.Errorf("invalid nsec format: %w", err)
		}
		if strKey, ok := decoded.(string); ok {
			secKey = strKey
		} else {
			return nil, errors.New("decoded nsec is not string")
		}
	} else if len(input) == 64 {
		// Hex
		if _, err := hex.DecodeString(input); err != nil {
			return nil, fmt.Errorf("invalid hex private key: %w", err)
		}
		secKey = input
	} else {
		return nil, errors.New("input must be a 64-character hex or bech32 nsec1... key")
	}

	if !validSecret(secKey) {
		return nil, errors.New("秘密鍵の範囲が不正です")
	}
	pubKey, err := gonostr.GetPublicKey(secKey)
	if err != nil {
		return nil, fmt.Errorf("failed to derive public key: %w", err)
	}

	nsec, err := nip19.EncodePrivateKey(secKey)
	if err != nil {
		return nil, fmt.Errorf("failed to encode nsec: %w", err)
	}

	npub, err := nip19.EncodePublicKey(pubKey)
	if err != nil {
		return nil, fmt.Errorf("failed to encode npub: %w", err)
	}

	return &models.AccountInfo{
		PubKey: pubKey,
		Npub:   npub,
		SecKey: secKey,
		Nsec:   nsec,
		Name:   "Nostr User",
	}, nil
}

// ParseAnyNostrID decodes any nostr identifier
func ParseAnyNostrID(input string) (*models.ParsedNostrID, error) {
	input = strings.TrimSpace(input)
	if strings.HasPrefix(input, "nostr:") {
		input = strings.TrimPrefix(input, "nostr:")
	}

	if strings.HasPrefix(input, "npub1") || strings.HasPrefix(input, "nsec1") ||
		strings.HasPrefix(input, "note1") || strings.HasPrefix(input, "nevent1") ||
		strings.HasPrefix(input, "naddr1") {
		prefix, val, err := nip19.Decode(input)
		if err != nil {
			return nil, err
		}

		res := &models.ParsedNostrID{Type: prefix}
		switch prefix {
		case "npub", "nsec", "note":
			if strVal, ok := val.(string); ok {
				res.Hex = strVal
			}
		case "nevent":
			if ep, ok := val.(gonostr.EventPointer); ok {
				res.Hex = ep.ID
				res.Relays = ep.Relays
				res.Pubkey = ep.Author
				res.Kind = ep.Kind
			}
		case "naddr":
			if ep, ok := val.(gonostr.EntityPointer); ok {
				res.Identifier = ep.Identifier
				res.Pubkey = ep.PublicKey
				res.Kind = ep.Kind
				res.Relays = ep.Relays
			}
		}
		return res, nil
	}

	if len(input) == 64 {
		return &models.ParsedNostrID{
			Type: "hex",
			Hex:  input,
		}, nil
	}

	// Could be a poll ID (d-tag)
	return &models.ParsedNostrID{
		Type:       "poll_id",
		Identifier: input,
	}, nil
}

// PublishSchedule creates and publishes a schedule poll event
func (c *Client) PublishSchedule(ctx context.Context, secKey string, hostName string, req models.CreateScheduleRequest) (*models.Schedule, error) {
	if !validSecret(secKey) {
		return nil, errors.New("秘密鍵の範囲が不正です")
	}
	pubKey, err := gonostr.GetPublicKey(secKey)
	if err != nil {
		return nil, fmt.Errorf("invalid secret key: %w", err)
	}

	hostNpub, _ := nip19.EncodePublicKey(pubKey)
	randomID := make([]byte, 16)
	if _, err := rand.Read(randomID); err != nil {
		return nil, err
	}
	pollID := "itustr_" + hex.EncodeToString(randomID)
	req.TargetPubKeys, err = NormalizePubkeys(req.TargetPubKeys)
	if err != nil {
		return nil, err
	}
	if err := validateSchedule(models.Schedule{Title: req.Title, Description: req.Description, Location: req.Location, Slots: req.Slots}); err != nil {
		return nil, err
	}

	slots := make([]models.CandidateSlot, len(req.Slots))
	copy(slots, req.Slots)
	for i := range slots {
		if slots[i].ID == "" {
			slots[i].ID = fmt.Sprintf("opt_%d", i+1)
		}
	}

	payload := PollContentPayload{
		Title:         req.Title,
		Description:   req.Description,
		Location:      req.Location,
		Slots:         slots,
		TargetPubKeys: req.TargetPubKeys,
		HostName:      hostName,
		CreatedAt:     time.Now().Unix(),
	}

	contentBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal content: %w", err)
	}

	tags := gonostr.Tags{
		{"d", pollID},
		{"title", req.Title},
		{"description", req.Description},
		{"location", req.Location},
		{"t", "itustr"},
		{"t", "schedule"},
		{"t", "poll"},
		{"client", "itustr"},
	}

	for _, slot := range slots {
		tags = append(tags, gonostr.Tag{"option", slot.ID, slot.Label, slot.Description})
	}

	for _, target := range req.TargetPubKeys {
		target = strings.TrimSpace(target)
		if strings.HasPrefix(target, "npub1") {
			_, decoded, err := nip19.Decode(target)
			if err == nil {
				if hexPub, ok := decoded.(string); ok {
					target = hexPub
				}
			}
		}
		if len(target) == 64 {
			tags = append(tags, gonostr.Tag{"p", target})
		}
	}

	if len(req.TargetPubKeys) > 0 {
		encrypted, err := seal(string(contentBytes), secKey, append(append([]string{}, req.TargetPubKeys...), pubKey))
		if err != nil {
			return nil, err
		}
		contentBytes = []byte(encrypted)
		// Sensitive fields are never duplicated into public tags.
		tags = gonostr.Tags{{"d", pollID}, {"t", "itustr"}}
	}

	ev := gonostr.Event{
		PubKey:    pubKey,
		CreatedAt: gonostr.Timestamp(time.Now().Unix()),
		Kind:      KindSchedulePoll,
		Tags:      tags,
		Content:   string(contentBytes),
	}

	if err := ev.Sign(secKey); err != nil {
		return nil, fmt.Errorf("failed to sign event: %w", err)
	}

	relays := req.Relays
	if len(relays) == 0 {
		return nil, errors.New("no relays provided")
	}

	published, err := c.publish(ctx, ev, relays)
	if err != nil {
		return nil, err
	}
	relays = published

	nevent, _ := nip19.EncodeEvent(ev.ID, relays, pubKey)
	naddr, _ := nip19.EncodeEntity(pubKey, KindSchedulePoll, pollID, relays)

	schedule := &models.Schedule{
		Encrypted:     len(req.TargetPubKeys) > 0,
		PollID:        pollID,
		EventID:       ev.ID,
		Nevent:        nevent,
		Naddr:         naddr,
		HostPubKey:    pubKey,
		HostNpub:      hostNpub,
		HostName:      hostName,
		Title:         req.Title,
		Description:   req.Description,
		Location:      req.Location,
		Slots:         slots,
		TargetPubKeys: req.TargetPubKeys,
		CreatedAt:     int64(ev.CreatedAt),
		Relays:        relays,
	}

	return schedule, nil
}

// PublishVote creates and publishes an RSVP vote event for a schedule
func (c *Client) PublishVote(ctx context.Context, secKey string, req models.SubmitVoteRequest, schedule models.Schedule) (*models.ParticipantVote, error) {
	if !validSecret(secKey) {
		return nil, errors.New("秘密鍵の範囲が不正です")
	}
	pubKey, err := gonostr.GetPublicKey(secKey)
	if err != nil {
		return nil, fmt.Errorf("invalid secret key: %w", err)
	}

	npub, _ := nip19.EncodePublicKey(pubKey)
	now, err := c.nextVoteTime(pubKey, schedule)
	if err != nil {
		return nil, err
	}

	payload := VoteContentPayload{
		PollID:          req.PollID,
		ParticipantName: req.ParticipantName,
		Answers:         req.Answers,
		Comment:         req.Comment,
		UpdatedAt:       now,
	}

	contentBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal vote content: %w", err)
	}

	dTag := fmt.Sprintf("itustr_vote_%s_%s", req.HostPubKey, req.PollID)
	aTag := fmt.Sprintf("%d:%s:%s", KindSchedulePoll, req.HostPubKey, req.PollID)

	tags := gonostr.Tags{
		{"d", dTag},
		{"a", aTag},
		{"p", req.HostPubKey},
		{"t", "itustr"},
		{"client", "itustr"},
	}
	if req.PollEventID != "" {
		tags = append(tags, gonostr.Tag{"e", req.PollEventID})
	}

	ev := gonostr.Event{
		PubKey:    pubKey,
		CreatedAt: gonostr.Timestamp(now),
		Kind:      KindScheduleVote,
		Tags:      tags,
		Content:   string(contentBytes),
	}

	if schedule.Encrypted {
		ev.Content, err = seal(ev.Content, secKey, append(append([]string{}, schedule.TargetPubKeys...), schedule.HostPubKey))
		if err != nil {
			return nil, err
		}
	}

	if err := ev.Sign(secKey); err != nil {
		return nil, fmt.Errorf("failed to sign vote event: %w", err)
	}

	if _, err := parseAuthorizedVote(&ev, schedule, secKey); err != nil {
		return nil, err
	}

	relays := req.Relays
	if len(relays) == 0 {
		return nil, errors.New("no relays provided for voting")
	}

	published, err := c.publish(ctx, ev, relays)
	if err != nil {
		return nil, err
	}

	vote := &models.ParticipantVote{PublishedRelays: published,
		EventID:         ev.ID,
		PollID:          req.PollID,
		HostPubKey:      req.HostPubKey,
		PubKey:          pubKey,
		Npub:            npub,
		ParticipantName: req.ParticipantName,
		Answers:         req.Answers,
		Comment:         req.Comment,
		CreatedAt:       int64(ev.CreatedAt),
		UpdatedAt:       now,
	}

	return vote, nil
}

// FetchScheduleWithVotes queries relays for a poll event and all associated votes
func (c *Client) FetchScheduleWithVotes(ctx context.Context, relays []string, identifier string, secKey string) (*models.ScheduleWithVotes, error) {

	parsed, err := ParseAnyNostrID(identifier)
	if err != nil {
		return nil, fmt.Errorf("failed to parse identifier: %w", err)
	}

	if parsed.Type != "naddr" && parsed.Type != "nevent" && parsed.Type != "note" && parsed.Type != "hex" {
		return nil, errors.New("Poll IDだけでは主催者を確認できません。naddr または nevent を使用してください")
	}
	if parsed.Type == "naddr" && (parsed.Kind != KindSchedulePoll || !gonostr.IsValidPublicKey(parsed.Pubkey)) {
		return nil, errors.New("日程のnaddrが不正です")
	}
	if parsed.Type != "naddr" && !validHexID(parsed.Hex) {
		return nil, errors.New("イベントIDが不正です")
	}
	if parsed.Type == "nevent" && parsed.Kind != 0 && parsed.Kind != KindSchedulePoll {
		return nil, errors.New("日程のイベントではありません")
	}

	// Merge relays from identifier if present
	allRelays := make([]string, 0, len(relays)+len(parsed.Relays))
	seenRelays := make(map[string]bool)
	for _, r := range append(relays, parsed.Relays...) {
		if !seenRelays[r] && strings.HasPrefix(r, "ws") {
			seenRelays[r] = true
			allRelays = append(allRelays, r)
		}
	}

	allRelays, err = ValidateRelays(allRelays)
	if err != nil {
		return nil, err
	}

	var pollEvent *gonostr.Event

	// Try finding poll by ID / d-tag / hex
	filters := make([]gonostr.Filter, 0)
	if parsed.Type == "hex" || parsed.Type == "note" || parsed.Type == "nevent" {
		filters = append(filters, gonostr.Filter{
			IDs:     []string{parsed.Hex},
			Authors: optionalAuthor(parsed.Pubkey),
			Kinds:   []int{KindSchedulePoll},
			Limit:   1,
		})
	}

	if parsed.Identifier != "" {
		f := gonostr.Filter{
			Kinds: []int{KindSchedulePoll},
			Tags:  gonostr.TagMap{"d": []string{parsed.Identifier}},
			Limit: 1,
		}
		if parsed.Pubkey != "" {
			f.Authors = []string{parsed.Pubkey}
		}
		filters = append(filters, f)
	}

	// Also fallback query by d-tag for raw strings
	if len(filters) == 0 {
		filters = append(filters, gonostr.Filter{
			Kinds: []int{KindSchedulePoll},
			Tags:  gonostr.TagMap{"d": []string{identifier}},
			Limit: 1,
		})
	}

	queryCtx, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()

	pollEvents, pollResponders, err := queryRelays(queryCtx, allRelays, filters)
	if err != nil {
		return nil, err
	}
	for _, ev := range pollEvents {
		for _, filter := range filters {
			if validEvent(ev, KindSchedulePoll) == nil && filter.Matches(ev) {
				if pollEvent == nil || newer(int64(ev.CreatedAt), ev.ID, int64(pollEvent.CreatedAt), pollEvent.ID) {
					pollEvent = ev
				}
			}
		}
	}

	if pollEvent == nil {
		return nil, fmt.Errorf("schedule not found for '%s' across relays", identifier)
	}

	schedule, err := decodeSchedule(pollEvent, allRelays, secKey)
	if err != nil {
		return nil, fmt.Errorf("failed to parse schedule event: %w", err)
	}

	// Fetch votes for this poll
	aTag := fmt.Sprintf("%d:%s:%s", KindSchedulePoll, schedule.HostPubKey, schedule.PollID)
	voteFilters := []gonostr.Filter{{Kinds: []int{KindScheduleVote}, Tags: gonostr.TagMap{"a": []string{aTag}}, Limit: 2000}}
	if len(schedule.TargetPubKeys) > 0 {
		voteFilters[0].Authors = append(append([]string{}, schedule.TargetPubKeys...), schedule.HostPubKey)
	}

	voteCtx, voteCancel := context.WithTimeout(ctx, 6*time.Second)
	defer voteCancel()

	// Map pubkey -> newest vote
	votesMap := make(map[string]*models.ParticipantVote)

	voteEvents, voteResponders, err := queryRelays(voteCtx, allRelays, voteFilters)
	if err != nil {
		return nil, err
	}
	for _, ev := range voteEvents {
		if ev != nil && ev.Kind == KindScheduleVote {
			vote, err := parseAuthorizedVote(ev, *schedule, secKey)
			if err == nil {
				existing, exists := votesMap[vote.PubKey]
				if !exists && len(votesMap) >= 2000 {
					return nil, errors.New("回答数の上限に達しました。集計の完全性を確認できません")
				}
				if !exists || newer(vote.CreatedAt, vote.EventID, existing.CreatedAt, existing.EventID) {
					votesMap[vote.PubKey] = vote
				}
			}
		}
	}

	votesList := make([]models.ParticipantVote, 0, len(votesMap))
	for _, v := range votesMap {
		own, _ := gonostr.GetPublicKey(secKey)
		if v.PubKey == own {
			c.rememberVote(*v, *schedule)
		}
		votesList = append(votesList, *v)
	}

	// Sort votes by created/updated time
	sort.Slice(votesList, func(i, j int) bool {
		return votesList[i].UpdatedAt < votesList[j].UpdatedAt
	})

	summaries, bestSlots := AggregateVotes(*schedule, votesList)

	warning := ""
	if pollResponders < len(allRelays) || voteResponders < len(allRelays) {
		warning = fmt.Sprintf("一部のリレーが応答しませんでした（日程 %d/%d、回答 %d/%d）。未取得の回答がある可能性があります。", pollResponders, len(allRelays), voteResponders, len(allRelays))
	}
	if len(votesMap) >= 2000 {
		warning = "回答数の上限に達しました。未取得の回答がある可能性があります。"
	}
	return &models.ScheduleWithVotes{SyncWarning: warning,
		Schedule:  *schedule,
		Votes:     votesList,
		Summaries: summaries,
		BestSlots: bestSlots,
	}, nil
}

// StartLiveVoteSubscription subscribes to votes in real-time
func (c *Client) StartLiveVoteSubscription(ctx context.Context, relays []string, schedule models.Schedule, secKey string, onVoteReceived func(models.ParticipantVote)) {
	c.mu.Lock()
	if cancel, exists := c.subCancels[coordinate(schedule)]; exists {
		cancel()
	}
	subCtx, cancel := context.WithCancel(ctx)
	c.subCancels[coordinate(schedule)] = cancel
	c.mu.Unlock()

	aTag := fmt.Sprintf("%d:%s:%s", KindSchedulePoll, schedule.HostPubKey, schedule.PollID)
	filters := []gonostr.Filter{{Kinds: []int{KindScheduleVote}, Tags: gonostr.TagMap{"a": []string{aTag}}, Limit: 2000}}
	if len(schedule.TargetPubKeys) > 0 {
		filters[0].Authors = append(append([]string{}, schedule.TargetPubKeys...), schedule.HostPubKey)
	}

	go liveVotes(subCtx, relays, filters, schedule, secKey, func(v models.ParticipantVote) {
		own, _ := gonostr.GetPublicKey(secKey)
		if v.PubKey == own {
			c.rememberVote(v, schedule)
		}
		onVoteReceived(v)
	})
}

// StopLiveVoteSubscription stops a subscription
func (c *Client) StopLiveVoteSubscription(pollID string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if cancel, exists := c.subCancels[pollID]; exists {
		cancel()
		delete(c.subCancels, pollID)
	}
}

// PublishProfile updates Kind 0 metadata on relays
func (c *Client) PublishProfile(ctx context.Context, secKey, name, about, picture string, relays []string) error {
	if !validSecret(secKey) {
		return errors.New("秘密鍵の範囲が不正です")
	}
	pubKey, err := gonostr.GetPublicKey(secKey)
	if err != nil {
		return err
	}

	meta := map[string]string{
		"name":    name,
		"about":   about,
		"picture": picture,
	}

	bytes, err := json.Marshal(meta)
	if err != nil {
		return err
	}

	ev := gonostr.Event{
		PubKey:    pubKey,
		CreatedAt: gonostr.Timestamp(time.Now().Unix()),
		Kind:      KindProfile,
		Tags:      gonostr.Tags{},
		Content:   string(bytes),
	}

	if err := ev.Sign(secKey); err != nil {
		return err
	}

	_, err = c.publish(ctx, ev, relays)
	return err
}

// TestRelays checks connectivity and latency of provided relays
func (c *Client) TestRelays(ctx context.Context, relays []models.RelayInfo) []models.RelayInfo {
	var wg sync.WaitGroup
	result := make([]models.RelayInfo, len(relays))

	for i, r := range relays {
		wg.Add(1)
		go func(idx int, info models.RelayInfo) {
			defer wg.Done()
			res := info
			start := time.Now()
			testCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
			defer cancel()

			if _, err := ValidateRelays([]string{info.URL}); err != nil {
				res.Status = "error"
				res.LatencyMs = -1
				result[idx] = res
				return
			}
			relay, err := connectRelay(testCtx, info.URL)
			if err != nil || relay == nil {
				res.Status = "error"
				res.LatencyMs = -1
			} else {
				// quick test query
				defer relay.Close()
				_, queryErr := relay.QuerySync(testCtx, gonostr.Filter{Limit: 1})
				if queryErr != nil {
					res.Status = "error"
					res.LatencyMs = -1
					result[idx] = res
					return
				}
				res.Status = "connected"
				res.LatencyMs = time.Since(start).Milliseconds()
			}
			result[idx] = res
		}(i, r)
	}

	wg.Wait()
	return result
}

// Helper: ParseScheduleEvent
func ParseScheduleEvent(ev *gonostr.Event, relays []string) (*models.Schedule, error) {
	hostNpub, _ := nip19.EncodePublicKey(ev.PubKey)
	var payload PollContentPayload
	if err := json.Unmarshal([]byte(ev.Content), &payload); err != nil {
		return nil, err
	}

	pollID := ""
	title := payload.Title
	desc := payload.Description
	location := payload.Location

	slots := payload.Slots
	if len(slots) == 0 {
		slots = make([]models.CandidateSlot, 0)
	}

	targetPubkeys := payload.TargetPubKeys
	if targetPubkeys == nil {
		targetPubkeys = make([]string, 0)
	}

	for _, tag := range ev.Tags {
		if len(tag) < 2 {
			continue
		}
		switch tag[0] {
		case "d":
			pollID = tag[1]
		case "title":
			if title == "" {
				title = tag[1]
			}
		case "description":
			if desc == "" {
				desc = tag[1]
			}
		case "location":
			if location == "" {
				location = tag[1]
			}
		case "option":
			if len(slots) == 0 && len(tag) >= 3 {
				slotDesc := ""
				if len(tag) >= 4 {
					slotDesc = tag[3]
				}
				slots = append(slots, models.CandidateSlot{
					ID:          tag[1],
					Label:       tag[2],
					Description: slotDesc,
				})
			}
		case "p":
			if len(payload.TargetPubKeys) == 0 {
				targetPubkeys = append(targetPubkeys, tag[1])
			}
		}
	}

	if pollID == "" {
		pollID = ev.ID
	}
	if title == "" {
		title = "日程調整 (Untitled Schedule)"
	}

	nevent, _ := nip19.EncodeEvent(ev.ID, relays, ev.PubKey)
	naddr, _ := nip19.EncodeEntity(ev.PubKey, ev.Kind, pollID, relays)

	hostName := payload.HostName
	if hostName == "" {
		if len(hostNpub) > 12 {
			hostName = hostNpub[:8] + "..." + hostNpub[len(hostNpub)-4:]
		} else {
			hostName = "Host"
		}
	}

	return &models.Schedule{
		PollID:        pollID,
		EventID:       ev.ID,
		Nevent:        nevent,
		Naddr:         naddr,
		HostPubKey:    ev.PubKey,
		HostNpub:      hostNpub,
		HostName:      hostName,
		Title:         title,
		Description:   desc,
		Location:      location,
		Deadline:      payload.Deadline,
		Slots:         slots,
		TargetPubKeys: targetPubkeys,
		CreatedAt:     int64(ev.CreatedAt),
		Relays:        relays,
	}, nil
}

// Helper: ParseVoteEvent
func ParseVoteEvent(ev *gonostr.Event, pollID string) (*models.ParticipantVote, error) {
	npub, _ := nip19.EncodePublicKey(ev.PubKey)
	var payload VoteContentPayload
	if err := json.Unmarshal([]byte(ev.Content), &payload); err != nil {
		// Fallback empty answers
		payload = VoteContentPayload{
			PollID:          pollID,
			ParticipantName: npub[:8],
			Answers:         make(map[string]string),
			UpdatedAt:       int64(ev.CreatedAt),
		}
	}

	name := payload.ParticipantName
	if name == "" {
		name = npub[:8] + "..." + npub[len(npub)-4:]
	}

	updatedAt := int64(ev.CreatedAt)

	return &models.ParticipantVote{
		EventID:         ev.ID,
		PollID:          pollID,
		PubKey:          ev.PubKey,
		Npub:            npub,
		ParticipantName: name,
		Answers:         payload.Answers,
		Comment:         payload.Comment,
		CreatedAt:       int64(ev.CreatedAt),
		UpdatedAt:       updatedAt,
	}, nil
}

// Helper: AggregateVotes
func AggregateVotes(schedule models.Schedule, votes []models.ParticipantVote) ([]models.SlotSummary, []string) {
	summaries := make([]models.SlotSummary, len(schedule.Slots))
	maxScore := -1

	for i, slot := range schedule.Slots {
		sum := models.SlotSummary{
			SlotID:     slot.ID,
			VoterNames: make([]string, 0),
		}

		for _, vote := range votes {
			ans, ok := vote.Answers[slot.ID]
			if !ok {
				continue
			}
			switch ans {
			case "yes":
				sum.YesCount++
				sum.Score += 2
				sum.VoterNames = append(sum.VoterNames, vote.ParticipantName)
			case "maybe":
				sum.MaybeCount++
				sum.Score += 1
				sum.VoterNames = append(sum.VoterNames, vote.ParticipantName+"(△)")
			case "no":
				sum.NoCount++
			}
		}

		if sum.Score > maxScore {
			maxScore = sum.Score
		}
		summaries[i] = sum
	}

	bestSlots := make([]string, 0)
	if maxScore > 0 {
		for _, sum := range summaries {
			if sum.Score == maxScore {
				bestSlots = append(bestSlots, sum.SlotID)
			}
		}
	}

	return summaries, bestSlots
}
