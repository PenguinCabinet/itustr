package nostr

// The small NIP-01 transport below avoids the shared Connection pointer race in
// go-nostr v0.52.3. go-nostr remains the event, signature and NIP-19/44 library.
import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/coder/websocket"
	gonostr "github.com/nbd-wtf/go-nostr"
)

type wireRelay struct {
	conn   *websocket.Conn
	ctx    context.Context
	cancel context.CancelFunc
}

func connectRelay(ctx context.Context, address string) (*wireRelay, error) {
	conn, _, err := websocket.Dial(ctx, address, nil)
	if err != nil {
		return nil, err
	}
	conn.SetReadLimit(maxContent + 65536)
	lifetime, cancel := context.WithCancel(context.Background())
	return &wireRelay{conn: conn, ctx: lifetime, cancel: cancel}, nil
}

func (r *wireRelay) Context() context.Context { return r.ctx }
func (r *wireRelay) Close() error             { r.cancel(); return r.conn.CloseNow() }
func (r *wireRelay) write(ctx context.Context, value any) error {
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return r.conn.Write(ctx, websocket.MessageText, raw)
}
func (r *wireRelay) read(ctx context.Context) ([]json.RawMessage, error) {
	_, raw, err := r.conn.Read(ctx)
	if err != nil {
		r.cancel()
		return nil, err
	}
	var frame []json.RawMessage
	if json.Unmarshal(raw, &frame) != nil || len(frame) < 2 {
		return nil, errors.New("不正なリレーメッセージです")
	}
	return frame, nil
}
func frameString(raw json.RawMessage) string { var s string; _ = json.Unmarshal(raw, &s); return s }

func (r *wireRelay) Publish(ctx context.Context, ev gonostr.Event) error {
	if err := r.write(ctx, []any{"EVENT", ev}); err != nil {
		return err
	}
	for {
		frame, err := r.read(ctx)
		if err != nil {
			return err
		}
		if frameString(frame[0]) != "OK" || frameString(frame[1]) != ev.ID {
			continue
		}
		var accepted bool
		if len(frame) < 4 || json.Unmarshal(frame[2], &accepted) != nil || !accepted {
			return errors.New("リレーがイベントを拒否しました")
		}
		return nil
	}
}

type wireSubscription struct {
	Events            chan *gonostr.Event
	EndOfStoredEvents chan struct{}
	ClosedReason      chan string
	cancel            context.CancelFunc
}

func (s *wireSubscription) Unsub() { s.cancel() }

func (r *wireRelay) Subscribe(ctx context.Context, filters []gonostr.Filter) (*wireSubscription, error) {
	subCtx, cancel := context.WithCancel(ctx)
	request := []any{"REQ", "itustr"}
	for _, f := range filters {
		request = append(request, f)
	}
	if err := r.write(subCtx, request); err != nil {
		cancel()
		return nil, err
	}
	s := &wireSubscription{Events: make(chan *gonostr.Event), EndOfStoredEvents: make(chan struct{}, 1), ClosedReason: make(chan string, 1), cancel: cancel}
	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-subCtx.Done():
				return
			case <-ticker.C:
				pingCtx, stop := context.WithTimeout(subCtx, 10*time.Second)
				err := r.conn.Ping(pingCtx)
				stop()
				if err != nil {
					cancel()
					return
				}
			}
		}
	}()
	go func() {
		defer close(s.Events)
		defer cancel()
		for {
			frame, err := r.read(subCtx)
			if err != nil {
				select {
				case s.ClosedReason <- "接続が終了しました":
				default:
				}
				return
			}
			if frameString(frame[1]) != "itustr" {
				continue
			}
			switch frameString(frame[0]) {
			case "EVENT":
				if len(frame) != 3 {
					continue
				}
				var ev gonostr.Event
				if json.Unmarshal(frame[2], &ev) != nil || validEvent(&ev, ev.Kind) != nil {
					continue
				}
				matches := false
				for _, f := range filters {
					if f.Matches(&ev) {
						matches = true
						break
					}
				}
				if matches {
					select {
					case s.Events <- &ev:
					case <-subCtx.Done():
						return
					}
				}
			case "EOSE":
				select {
				case s.EndOfStoredEvents <- struct{}{}:
				default:
				}
			case "CLOSED":
				select {
				case s.ClosedReason <- "リレーが購読を拒否しました":
				default:
				}
				return
			}
		}
	}()
	return s, nil
}

func (r *wireRelay) QuerySync(ctx context.Context, filter gonostr.Filter) ([]*gonostr.Event, error) {
	s, err := r.Subscribe(ctx, []gonostr.Filter{filter})
	if err != nil {
		return nil, err
	}
	defer s.Unsub()
	events := []*gonostr.Event{}
	for {
		select {
		case ev, ok := <-s.Events:
			if !ok {
				return nil, errors.New("購読が終了しました")
			}
			events = append(events, ev)
			if len(events) > 100 {
				return nil, errors.New("接続テストの応答が多すぎます")
			}
		case <-s.EndOfStoredEvents:
			return events, nil
		case <-s.ClosedReason:
			return nil, errors.New("購読を拒否されました")
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
}
