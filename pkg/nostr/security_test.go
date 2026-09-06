package nostr

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"
	gonostr "github.com/nbd-wtf/go-nostr"
	"github.com/nbd-wtf/go-nostr/nip19"
	"itustr/pkg/models"
)

func account(t *testing.T) *models.AccountInfo {
	t.Helper()
	a, e := GenerateKeypair()
	if e != nil {
		t.Fatal(e)
	}
	return a
}
func signedVote(t *testing.T, secret string, s models.Schedule) *gonostr.Event {
	t.Helper()
	payload, _ := json.Marshal(VoteContentPayload{PollID: s.PollID, ParticipantName: "Alice", Answers: map[string]string{"slot": "yes"}, UpdatedAt: 9999999999})
	ev := &gonostr.Event{Kind: KindScheduleVote, CreatedAt: gonostr.Now(), Tags: gonostr.Tags{{"d", "vote"}, {"a", coordinate(s)}, {"e", s.EventID}}, Content: string(payload)}
	if err := ev.Sign(secret); err != nil {
		t.Fatal(err)
	}
	return ev
}

func TestRejectSpoofingAndCrossPollVotes(t *testing.T) {
	host, guest, attacker := account(t), account(t), account(t)
	s := models.Schedule{PollID: "poll", EventID: strings.Repeat("a", 64), HostPubKey: host.PubKey, TargetPubKeys: []string{guest.PubKey}, Slots: []models.CandidateSlot{{ID: "slot", Label: "slot"}}}
	ev := signedVote(t, guest.SecKey, s)
	v, err := parseAuthorizedVote(ev, s, host.SecKey)
	if err != nil || v.PubKey != guest.PubKey || v.UpdatedAt != int64(ev.CreatedAt) {
		t.Fatalf("valid vote: %v, %v", v, err)
	}
	cases := []struct {
		name   string
		mutate func(*gonostr.Event)
		resign bool
	}{
		{"tampered content", func(e *gonostr.Event) { e.Content = `{}` }, false},
		{"forged ID", func(e *gonostr.Event) { e.ID = strings.Repeat("b", 64) }, false},
		{"forged signature", func(e *gonostr.Event) { e.Sig = strings.Repeat("0", 128) }, false},
		{"other host", func(e *gonostr.Event) { e.Tags[1][1] = "31923:" + attacker.PubKey + ":poll" }, true},
		{"ambiguous reference", func(e *gonostr.Event) { e.Tags = append(e.Tags, gonostr.Tag{"a", coordinate(s)}) }, true},
		{"other revision", func(e *gonostr.Event) { e.Tags[2][1] = strings.Repeat("b", 64) }, true},
		{"future timestamp", func(e *gonostr.Event) { e.CreatedAt = gonostr.Timestamp(time.Now().Unix() + 3600) }, true},
		{"invalid answers", func(e *gonostr.Event) {
			e.Content = `{"pollId":"poll","participantName":"Alice","answers":{"unknown":"yes"}}`
		}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := signedVote(t, guest.SecKey, s)
			tc.mutate(e)
			if tc.resign {
				if err := e.Sign(guest.SecKey); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := parseAuthorizedVote(e, s, host.SecKey); err == nil {
				t.Fatal("accepted malicious event")
			}
		})
	}
	if _, err := parseAuthorizedVote(signedVote(t, attacker.SecKey, s), s, host.SecKey); err == nil {
		t.Fatal("accepted uninvited signer with same display name")
	}
}

func TestPrivateContentAndTampering(t *testing.T) {
	host, guest, other := account(t), account(t), account(t)
	ciphertext, err := seal(`{"secret":"private location"}`, host.SecKey, []string{host.PubKey, guest.PubKey})
	if err != nil {
		t.Fatal(err)
	}
	ev := &gonostr.Event{PubKey: host.PubKey, Content: ciphertext}
	if strings.Contains(ciphertext, "private location") {
		t.Fatal("plaintext leaked")
	}
	for _, a := range []*models.AccountInfo{host, guest} {
		plain, encrypted, err := openContent(ev, a.SecKey)
		if err != nil || !encrypted || !strings.Contains(plain, "private location") {
			t.Fatalf("cannot decrypt: %v", err)
		}
	}
	if _, _, err := openContent(ev, other.SecKey); err == nil {
		t.Fatal("outsider decrypted")
	}
	var env privateEnvelope
	json.Unmarshal([]byte(ciphertext), &env)
	b := []byte(env.Recipients[guest.PubKey])
	if b[60] == 'A' {
		b[60] = 'B'
	} else {
		b[60] = 'A'
	}
	env.Recipients[guest.PubKey] = string(b)
	raw, _ := json.Marshal(env)
	ev.Content = string(raw)
	if _, _, err := openContent(ev, guest.SecKey); err == nil {
		t.Fatal("tampered ciphertext decrypted")
	}
}

func TestIdentifiersKeysAndOrdering(t *testing.T) {
	for _, key := range []string{"", strings.Repeat("0", 64), strings.Repeat("f", 64), "abcd"} {
		if _, err := ImportPrivateKey(key); err == nil {
			t.Fatalf("invalid secret accepted: %q", key)
		}
	}
	if !newer(2, "b", 1, "a") || newer(1, "a", 2, "b") || !newer(1, "a", 1, "b") || newer(1, "b", 1, "a") {
		t.Fatal("bad replaceable event ordering")
	}
	c := NewClient()
	if _, err := c.FetchScheduleWithVotes(context.Background(), nil, "itustr_fake", account(t).SecKey); err == nil {
		t.Fatal("unbound Poll ID accepted")
	}
	for _, r := range []string{"ws://localhost", "https://relay.test", "wss://user:pass@relay.test", "wss:///"} {
		if _, err := ValidateRelays([]string{r}); err == nil {
			t.Fatalf("unsafe relay: %s", r)
		}
	}
}

// A real local TLS/WebSocket relay; no public relay receives test data.
func testRelay(t *testing.T) (string, func() []gonostr.Event) {
	t.Helper()
	var mu sync.Mutex
	events := []gonostr.Event{}
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer conn.CloseNow()
		ctx := r.Context()
		send := func(v any) { raw, _ := json.Marshal(v); _ = conn.Write(ctx, websocket.MessageText, raw) }
		for {
			_, raw, err := conn.Read(ctx)
			if err != nil {
				return
			}
			var msg []json.RawMessage
			if json.Unmarshal(raw, &msg) != nil || len(msg) < 2 {
				continue
			}
			var command string
			json.Unmarshal(msg[0], &command)
			switch command {
			case "EVENT":
				var ev gonostr.Event
				if json.Unmarshal(msg[1], &ev) != nil {
					continue
				}
				if r.URL.Path == "/drop" {
					return
				}
				if r.URL.Path == "/wrong" {
					send([]any{"OK", strings.Repeat("0", 64), true, "wrong event"})
					return
				}
				ok := r.URL.Path != "/reject"
				if ok {
					mu.Lock()
					events = append(events, ev)
					mu.Unlock()
				}
				send([]any{"OK", ev.ID, ok, "test acknowledgement"})
			case "REQ":
				if r.URL.Path == "/silent" {
					continue
				}
				var id string
				json.Unmarshal(msg[1], &id)
				mu.Lock()
				snapshot := append([]gonostr.Event{}, events...)
				mu.Unlock()
				for _, event := range snapshot {
					for _, rawFilter := range msg[2:] {
						var f gonostr.Filter
						json.Unmarshal(rawFilter, &f)
						if f.Matches(&event) {
							send([]any{"EVENT", id, event})
							break
						}
					}
				}
				send([]any{"EOSE", id})
			}
		}
	}))
	old := http.DefaultClient.Transport
	http.DefaultClient.Transport = server.Client().Transport
	t.Cleanup(func() { http.DefaultClient.Transport = old; server.Close() })
	return "wss" + strings.TrimPrefix(server.URL, "https"), func() []gonostr.Event { mu.Lock(); defer mu.Unlock(); return append([]gonostr.Event{}, events...) }
}

func TestPrivateScheduleRoundTripAndRelayFailures(t *testing.T) {
	relay, events := testRelay(t)
	host, guest, outsider := account(t), account(t), account(t)
	c := NewClient()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	req := models.CreateScheduleRequest{Title: "Private meeting", Location: "Secret room", Slots: []models.CandidateSlot{{ID: "slot", Label: "Tomorrow"}}, TargetPubKeys: []string{guest.Npub}, Relays: []string{relay, relay + "/reject"}}
	schedule, err := c.PublishSchedule(ctx, host.SecKey, "Host", req)
	if err != nil {
		t.Fatal(err)
	}
	if len(schedule.Relays) != 1 || schedule.Relays[0] != relay || !schedule.Encrypted {
		t.Fatalf("wrong publish status: %+v", schedule)
	}
	wire := events()[0]
	raw, _ := json.Marshal(wire)
	if strings.Contains(string(raw), req.Title) || strings.Contains(string(raw), req.Location) {
		t.Fatal("private event leaked into content/tags")
	}
	// No configured relay is required when the naddr contains usable hints.
	loaded, err := c.FetchScheduleWithVotes(ctx, nil, schedule.Naddr, guest.SecKey)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Schedule.Location != req.Location {
		t.Fatal("private schedule failed to round trip")
	}
	if _, err := c.FetchScheduleWithVotes(ctx, nil, schedule.Naddr, outsider.SecKey); err == nil {
		t.Fatal("outsider opened private schedule")
	}
	voteReq := models.SubmitVoteRequest{PollID: schedule.PollID, HostPubKey: host.PubKey, PollEventID: schedule.EventID, ParticipantName: "Guest", Answers: map[string]string{"slot": "yes"}, Comment: "Private comment", Relays: loaded.Schedule.Relays}
	if _, err := c.PublishVote(ctx, guest.SecKey, voteReq, loaded.Schedule); err != nil {
		t.Fatal(err)
	}
	loaded, err = c.FetchScheduleWithVotes(ctx, nil, schedule.Naddr, host.SecKey)
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Votes) != 1 || loaded.Votes[0].Comment != "Private comment" || loaded.Summaries[0].Score != 2 {
		t.Fatalf("votes failed to round trip: %+v", loaded.Votes)
	}
	for _, ev := range events() {
		if strings.Contains(ev.Content, "Private comment") {
			t.Fatal("vote leaked plaintext")
		}
	}
	req.Relays = []string{relay + "/reject"}
	if _, err := c.PublishSchedule(ctx, host.SecKey, "Host", req); err == nil {
		t.Fatal("all rejected schedule reported success")
	}
	voteReq.Relays = req.Relays
	if _, err := c.PublishVote(ctx, guest.SecKey, voteReq, loaded.Schedule); err == nil {
		t.Fatal("all rejected vote reported success")
	}
	if err := c.PublishProfile(ctx, host.SecKey, "Host", "", "", req.Relays); err == nil {
		t.Fatal("all rejected profile reported success")
	}
	for _, path := range []string{"/drop", "/wrong"} {
		if err := c.PublishProfile(ctx, host.SecKey, "Host", "", "", []string{relay + path}); err == nil {
			t.Fatal("disconnect or wrong acknowledgement reported success")
		}
	}
	status := c.TestRelays(ctx, []models.RelayInfo{{URL: relay, Enabled: true}})
	if len(status) != 1 || status[0].Status != "connected" {
		t.Fatal("relay test failed")
	}
	// A valid signature by another host cannot satisfy an author-bound naddr.
	wrong, _ := nip19.EncodeEntity(outsider.PubKey, KindSchedulePoll, schedule.PollID, []string{relay})
	if _, err := c.FetchScheduleWithVotes(ctx, nil, wrong, guest.SecKey); err == nil {
		t.Fatal("wrong host accepted")
	}
	wrongEvent, _ := nip19.EncodeEvent(schedule.EventID, []string{relay}, outsider.PubKey)
	if _, err := c.FetchScheduleWithVotes(ctx, nil, wrongEvent, guest.SecKey); err == nil {
		t.Fatal("nevent with mismatched author accepted")
	}
}

func TestTimeoutIsNotAnEmptySuccessfulQuery(t *testing.T) {
	relay, _ := testRelay(t)
	filters := []gonostr.Filter{{Kinds: []int{KindScheduleVote}}}
	ctx, cancel := context.WithTimeout(context.Background(), 150*time.Millisecond)
	defer cancel()
	if _, _, err := queryRelays(ctx, []string{relay + "/silent"}, filters); err == nil {
		t.Fatal("timeout reported as empty success")
	}
	ctx2, cancel2 := context.WithTimeout(context.Background(), 150*time.Millisecond)
	defer cancel2()
	if _, completed, err := queryRelays(ctx2, []string{relay, relay + "/silent"}, filters); err != nil || completed != 1 {
		t.Fatalf("partial completion: %d %v", completed, err)
	}
}

func TestRapidUpdatesHaveIncreasingTimestamps(t *testing.T) {
	c := NewClient()
	s := models.Schedule{PollID: "poll", HostPubKey: "host"}
	first, err := c.nextVoteTime("guest", s)
	if err != nil {
		t.Fatal(err)
	}
	second, err := c.nextVoteTime("guest", s)
	if err != nil || second <= first {
		t.Fatal("same-second update could lose by event ID tie")
	}
	c.rememberVote(models.ParticipantVote{PubKey: "guest", CreatedAt: second + 1}, s)
	third, err := c.nextVoteTime("guest", s)
	if err != nil || third <= second+1 {
		t.Fatal("received newer own vote was ignored")
	}
}

func TestLiveSubscriptionRejectsLateOldAnswer(t *testing.T) {
	relay, _ := testRelay(t)
	host, guest := account(t), account(t)
	s := models.Schedule{PollID: "poll", HostPubKey: host.PubKey, EventID: strings.Repeat("a", 64), TargetPubKeys: []string{guest.PubKey}, Slots: []models.CandidateSlot{{ID: "slot", Label: "slot"}}}
	c := NewClient()
	newest := signedVote(t, guest.SecKey, s)
	old := signedVote(t, guest.SecKey, s)
	old.CreatedAt--
	old.Sign(guest.SecKey)
	if _, err := c.publish(context.Background(), *newest, []string{relay}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.publish(context.Background(), *old, []string{relay}); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	received := make(chan models.ParticipantVote, 4)
	c.StartLiveVoteSubscription(ctx, []string{relay}, s, host.SecKey, func(v models.ParticipantVote) { received <- v })
	defer c.StopLiveVoteSubscription(coordinate(s))
	select {
	case v := <-received:
		if v.EventID != newest.ID {
			t.Fatal("wrong initial answer")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("no live answer")
	}
	select {
	case <-received:
		t.Fatal("old answer replayed")
	case <-time.After(100 * time.Millisecond):
	}
}
