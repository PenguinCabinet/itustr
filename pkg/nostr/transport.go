package nostr

import (
	"context"
	"errors"
	"sync"
	"time"

	gonostr "github.com/nbd-wtf/go-nostr"
	"itustr/pkg/models"
)

type queryResult struct {
	events   []*gonostr.Event
	complete bool
}

// A relay that times out must not be interpreted as an empty, complete result.
// Verify IDs before deduplication so a malicious relay cannot poison that cache.
func queryRelays(ctx context.Context, relays []string, filters []gonostr.Filter) ([]*gonostr.Event, int, error) {
	results := make(chan queryResult, len(relays))
	for _, address := range relays {
		go func(address string) {
			result := queryResult{}
			defer func() { results <- result }()
			relay, err := connectRelay(ctx, address)
			if err != nil {
				return
			}
			defer relay.Close()
			sub, err := relay.Subscribe(ctx, filters)
			if err != nil {
				return
			}
			defer sub.Unsub()
			for {
				select {
				case ev, ok := <-sub.Events:
					if !ok {
						return
					}
					if len(result.events) >= 4000 {
						return
					}
					if ev != nil && ev.CheckID() {
						result.events = append(result.events, ev)
					}
				case <-sub.EndOfStoredEvents:
					result.complete = true
					return
				case <-sub.ClosedReason:
					return
				case <-ctx.Done():
					return
				}
			}
		}(address)
	}
	all := []*gonostr.Event{}
	seen := map[string]bool{}
	completed := 0
	for range relays {
		r := <-results
		if r.complete {
			completed++
		}
		for _, ev := range r.events {
			if !seen[ev.ID] {
				seen[ev.ID] = true
				all = append(all, ev)
			}
		}
	}
	if completed == 0 {
		return nil, 0, errors.New("リレーから完全な応答を取得できません。接続を確認して再取得してください")
	}
	return all, completed, nil
}

// Each relay reconnects independently. All merging happens after full validation.
func liveVotes(ctx context.Context, relays []string, filters []gonostr.Filter, schedule models.Schedule, secret string, receive func(models.ParticipantVote)) {
	incoming := make(chan *gonostr.Event, 64)
	var wg sync.WaitGroup
	for _, address := range relays {
		wg.Add(1)
		go func(address string) {
			defer wg.Done()
			delay := time.Second
			for ctx.Err() == nil {
				dialCtx, cancel := context.WithTimeout(ctx, 6*time.Second)
				relay, err := connectRelay(dialCtx, address)
				cancel()
				if err == nil {
					sub, err := relay.Subscribe(ctx, filters)
					if err == nil {
						connected := time.Now()
					stream:
						for {
							select {
							case ev, ok := <-sub.Events:
								if !ok {
									break stream
								}
								select {
								case incoming <- ev:
								case <-ctx.Done():
									break stream
								}
							case <-sub.ClosedReason:
								break stream
							case <-sub.EndOfStoredEvents:
							// The subscription remains live after the initial snapshot.
							case <-relay.Context().Done():
								break stream
							case <-ctx.Done():
								break stream
							}
						}
						sub.Unsub()
						if time.Since(connected) > time.Minute {
							delay = time.Second
						}
					}
					relay.Close()
				}
				timer := time.NewTimer(delay)
				select {
				case <-ctx.Done():
					timer.Stop()
					return
				case <-timer.C:
				}
				if delay < 30*time.Second {
					delay *= 2
					if delay > 30*time.Second {
						delay = 30 * time.Second
					}
				}
			}
		}(address)
	}
	go func() { wg.Wait(); close(incoming) }()
	latest := map[string]models.ParticipantVote{}
	for ev := range incoming {
		vote, err := parseAuthorizedVote(ev, schedule, secret)
		if err != nil {
			continue
		}
		old, exists := latest[vote.PubKey]
		if !exists && len(latest) >= 2000 {
			continue
		}
		var previous *models.ParticipantVote
		if exists {
			previous = &old
		}
		merged, changed := mergeParticipantVote(previous, *vote)
		if !changed {
			continue
		}
		latest[vote.PubKey] = *merged

		if ctx.Err() == nil {
			receive(*merged)
		}
	}
}
