package nostr

import (
	"context"
	gonostr "github.com/nbd-wtf/go-nostr"
	"github.com/nbd-wtf/go-nostr/nip19"
	"itustr/pkg/models"
	"strings"
	"testing"
	"time"
)

func TestNIP52PublicRoundTrip(t *testing.T) {
	relay, events := testRelay(t)
	host, guest := account(t), account(t)
	c := NewClient()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	req := models.CreateScheduleRequest{Title: "Meeting", Description: "Plain description", Relays: []string{relay}, Slots: []models.CandidateSlot{
		{ID: "time", Label: "time", Start: 1790000000, End: 1790003600, TimeZone: "Asia/Tokyo"},
		{ID: "date", Label: "date", Kind: KindDateEvent, StartDate: "2026-09-23", EndDate: "2026-09-24"},
	}}
	s, err := c.PublishSchedule(ctx, host.SecKey, "Host", req)
	if err != nil {
		t.Fatal(err)
	}
	wire := events()
	if len(wire) != 3 || wire[0].Kind != 31923 || wire[1].Kind != 31922 || wire[2].Kind != 31924 {
		t.Fatalf("wrong bundle: %+v", wire)
	}
	if s.Protocol != ProtocolNIP52 || s.Encrypted || tagValue(&wire[0], "D") == "" || tagValue(&wire[0], "start_tzid") != "Asia/Tokyo" || wire[0].Content != req.Description {
		t.Fatal("nonstandard calendar content")
	}
	if tagValue(&wire[1], "end") != "2026-09-24" || tagValue(&wire[2], "a") != s.Slots[0].Address {
		t.Fatal("wrong dates/references")
	}
	loaded, err := c.FetchScheduleWithVotes(ctx, nil, s.Naddr, guest.SecKey)
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Schedule.Slots) != 2 || loaded.Schedule.Slots[0].Start != req.Slots[0].Start {
		t.Fatal("calendar did not round trip")
	}
	voteReq := models.SubmitVoteRequest{PollID: s.PollID, PollEventID: s.EventID, HostPubKey: s.HostPubKey, ParticipantName: "Guest", Comment: "Plain comment", Answers: map[string]string{s.Slots[0].ID: "yes", s.Slots[1].ID: "maybe"}}
	v, err := c.PublishVote(ctx, guest.SecKey, voteReq, *s)
	if err != nil {
		t.Fatal(err)
	}
	if len(v.Answers) != 2 {
		t.Fatal("batch lost answer")
	}
	wire = events()
	if wire[3].Content != "Plain comment" || tagValue(&wire[3], "status") != "accepted" || tagValue(&wire[4], "status") != "tentative" || tagValue(&wire[3], "e") != s.Slots[0].EventID {
		t.Fatal("nonstandard RSVP")
	}
	voteReq.Answers = map[string]string{s.Slots[0].ID: "no"}
	if _, err = c.PublishVote(ctx, guest.SecKey, voteReq, *s); err != nil {
		t.Fatal(err)
	}
	loaded, err = c.FetchScheduleWithVotes(ctx, nil, s.Naddr, host.SecKey)
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Votes) != 1 || loaded.Votes[0].Answers[s.Slots[0].ID] != "no" || loaded.Votes[0].Answers[s.Slots[1].ID] != "maybe" {
		t.Fatalf("partial update lost answers: %+v", loaded.Votes)
	}
	direct, _ := nip19.EncodeEvent(s.Slots[0].EventID, []string{relay}, host.PubKey)
	one, err := c.FetchScheduleWithVotes(ctx, nil, direct, guest.SecKey)
	if err != nil || len(one.Schedule.Slots) != 1 {
		t.Fatalf("direct event: %v", err)
	}
	// Standard clients need no itustr tags or JSON, and e is optional in NIP-52.
	external := gonostr.Event{Kind: 31925, CreatedAt: gonostr.Now(), Content: "External comment", Tags: gonostr.Tags{{"d", "external"}, {"a", s.Slots[0].Address}, {"status", "accepted"}}}
	if err = external.Sign(host.SecKey); err != nil {
		t.Fatal(err)
	}
	if _, err = c.publishBundle(ctx, []gonostr.Event{external}, []string{relay}); err != nil {
		t.Fatal(err)
	}
	loaded, err = c.FetchScheduleWithVotes(ctx, nil, s.Naddr, guest.SecKey)
	if err != nil || len(loaded.Votes) != 2 {
		t.Fatalf("external RSVP: %v", err)
	}
	// A calendar with an unavailable candidate must not yield a misleading partial table.
	missing := wire[2]
	missing.Tags = append(append(gonostr.Tags{}, missing.Tags...), gonostr.Tag{"a", "31923:" + host.PubKey + ":missing"})
	missing.Sign(host.SecKey)
	if _, _, err = decodeNIP52(ctx, &missing, []string{relay}); err == nil {
		t.Fatal("missing candidate accepted")
	}
	req.Relays = []string{relay + "/reject"}
	if _, err = c.PublishSchedule(ctx, host.SecKey, "Host", req); err == nil {
		t.Fatal("rejected bundle reported success")
	}
}

func TestNIP52RSVPValidationAndMerge(t *testing.T) {
	host, guest := account(t), account(t)
	addr := "31923:" + host.PubKey + ":slot"
	s := models.Schedule{Protocol: ProtocolNIP52, HostPubKey: host.PubKey, PollID: "poll", Slots: []models.CandidateSlot{{ID: addr, Address: addr, EventID: strings.Repeat("a", 64)}}}
	makeEvent := func() gonostr.Event {
		return gonostr.Event{Kind: 31925, CreatedAt: gonostr.Now(), Content: "comment", Tags: gonostr.Tags{{"d", "rsvp"}, {"a", addr}, {"status", "accepted"}, {"e", s.Slots[0].EventID}}}
	}
	for _, tc := range []struct {
		name   string
		mutate func(*gonostr.Event)
		tamper bool
	}{
		{"status", func(e *gonostr.Event) { e.Tags[2][1] = "yes" }, false},
		{"wrong address", func(e *gonostr.Event) { e.Tags[1][1] = "31923:" + guest.PubKey + ":slot" }, false},
		{"old revision", func(e *gonostr.Event) { e.Tags[3][1] = strings.Repeat("b", 64) }, false},
		{"duplicate address", func(e *gonostr.Event) { e.Tags = append(e.Tags, gonostr.Tag{"a", addr}) }, false},
		{"tampered content", func(e *gonostr.Event) { e.Content = "forged" }, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := makeEvent()
			e.Sign(guest.SecKey)
			tc.mutate(&e)
			if !tc.tamper {
				e.Sign(guest.SecKey)
			}
			if _, err := parseRSVP(&e, s); err == nil {
				t.Fatal("invalid RSVP accepted")
			}
		})
	}
	first := models.ParticipantVote{CreatedAt: 200, EventID: "b", Answers: map[string]string{"a": "yes"}, AnswerVersions: map[string]models.AnswerVersion{"a": {CreatedAt: 200, EventID: "b"}}}
	second := models.ParticipantVote{CreatedAt: 100, EventID: "c", Answers: map[string]string{"b": "maybe"}, AnswerVersions: map[string]models.AnswerVersion{"b": {CreatedAt: 100, EventID: "c"}}}
	merged, changed := mergeParticipantVote(&first, second)
	if !changed || len(merged.Answers) != 2 || merged.CreatedAt != 200 {
		t.Fatal("out of order independent answer lost")
	}
	if _, changed = mergeParticipantVote(merged, second); changed {
		t.Fatal("duplicate changed state")
	}
	second.Answers = map[string]string{"a": "no"}
	second.AnswerVersions = map[string]models.AnswerVersion{"a": {CreatedAt: 100, EventID: "c"}}
	if _, changed = mergeParticipantVote(merged, second); changed {
		t.Fatal("old answer rolled back state")
	}
}

func TestNIP52Dates(t *testing.T) {
	for _, slot := range []models.CandidateSlot{
		{Kind: 31922, StartDate: "2026-02-30"}, {Kind: 31922, StartDate: "2026-09-23", EndDate: "2026-09-23"},
		{Start: 100, End: 99}, {Start: 100, TimeZone: "not/a/timezone"},
	} {
		if _, err := slotTimeTags(slot); err == nil {
			t.Fatalf("invalid dates accepted: %+v", slot)
		}
	}
	tags, err := slotTimeTags(models.CandidateSlot{Start: 86400, End: 172800})
	if err != nil {
		t.Fatal(err)
	}
	days := 0
	for _, tag := range tags {
		if tag[0] == "D" {
			days++
			if tag[1] != "1" {
				t.Fatal("exclusive end included")
			}
		}
	}
	if days != 1 {
		t.Fatal("wrong D tags")
	}
}
