package main

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"itustr/pkg/models"
	"itustr/pkg/nostr"
	"itustr/pkg/storage"
)

// App struct
type App struct {
	ctx          context.Context
	store        *storage.Store
	nostrClient  *nostr.Client
	mu           sync.RWMutex
	schedules    map[string]models.Schedule
	startupError error
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{schedules: make(map[string]models.Schedule)}
}

// startup is called when the app starts.
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	store, err := storage.NewStore()
	if err != nil {
		a.startupError = err
		return
	}
	a.store = store
	a.nostrClient = nostr.NewClient()

	// Ensure account exists
	acc := a.store.GetAccount()
	if acc.SecKey == "" {
		newAcc, err := nostr.GenerateKeypair()
		if err != nil {
			a.startupError = err
			return
		}
		if err := a.store.SetAccount(*newAcc); err != nil {
			a.startupError = err
			return
		}
	}
}

func (a *App) getActiveRelayURLs() []string {
	relays := a.store.GetRelays()
	active := make([]string, 0)
	for _, r := range relays {
		if r.Enabled {
			active = append(active, r.URL)
		}
	}

	return active
}

// GetAccount returns current account info
func (a *App) GetAccount() (models.AccountInfo, error) {
	if a.startupError != nil {
		return models.AccountInfo{}, a.startupError
	}
	if a.store == nil {
		return models.AccountInfo{}, errors.New("設定の初期化が完了していません")
	}
	return publicAccount(a.store.GetAccount()), nil
}

// GenerateNewAccount creates and sets a new Nostr keypair
func (a *App) GenerateNewAccount() (models.AccountInfo, error) {
	acc, err := nostr.GenerateKeypair()
	if err != nil {
		return models.AccountInfo{}, err
	}
	if err := a.store.SetAccount(*acc); err != nil {
		return models.AccountInfo{}, err
	}
	a.clearSchedules()
	return publicAccount(*acc), nil
}

// ImportPrivateKey imports a key (nsec or hex)
func (a *App) ImportPrivateKey(key string) (models.AccountInfo, error) {
	acc, err := nostr.ImportPrivateKey(key)
	if err != nil {
		return models.AccountInfo{}, err
	}
	existing := a.store.GetAccount()
	if existing.Name != "" && existing.Name != "Nostr User" {
		acc.Name = existing.Name
		acc.About = existing.About
		acc.Picture = existing.Picture
	}
	if err := a.store.SetAccount(*acc); err != nil {
		return models.AccountInfo{}, err
	}
	a.clearSchedules()
	return publicAccount(*acc), nil
}

// UpdateProfile modifies profile info and optionally publishes Kind 0 to relays
func (a *App) UpdateProfile(name, about, picture string, publishToNostr bool) (models.AccountInfo, error) {
	acc := a.store.GetAccount()
	acc.Name = strings.TrimSpace(name)
	acc.About = strings.TrimSpace(about)
	acc.Picture = strings.TrimSpace(picture)

	if err := a.store.SetAccount(acc); err != nil {
		return models.AccountInfo{}, err
	}

	if publishToNostr && acc.SecKey != "" {
		relays := a.getActiveRelayURLs()
		if err := a.nostrClient.PublishProfile(a.ctx, acc.SecKey, acc.Name, acc.About, acc.Picture, relays); err != nil {
			return models.AccountInfo{}, err
		}
	}

	return publicAccount(acc), nil
}

// GetRelays returns all configured relays
func (a *App) GetRelays() []models.RelayInfo {
	if a.store == nil {
		return nil
	}
	return a.store.GetRelays()
}

// AddRelay adds a new relay URL
func (a *App) AddRelay(url string) ([]models.RelayInfo, error) {
	url = strings.TrimSpace(url)
	if _, err := nostr.ValidateRelays([]string{url}); err != nil {
		return nil, err
	}
	if err := a.store.AddRelay(url); err != nil {
		return nil, err
	}
	return a.store.GetRelays(), nil
}

// RemoveRelay removes a relay URL
func (a *App) RemoveRelay(url string) ([]models.RelayInfo, error) {
	if err := a.store.RemoveRelay(url); err != nil {
		return nil, err
	}
	return a.store.GetRelays(), nil
}

// ToggleRelay enables or disables a relay
func (a *App) ToggleRelay(url string, enabled bool) ([]models.RelayInfo, error) {
	if err := a.store.ToggleRelay(url, enabled); err != nil {
		return nil, err
	}
	return a.store.GetRelays(), nil
}

// TestRelays checks all relays connectivity
func (a *App) TestRelays() []models.RelayInfo {
	relays := a.store.GetRelays()
	tested := a.nostrClient.TestRelays(a.ctx, relays)
	_ = a.store.SetRelays(tested)
	return tested
}

// CreateSchedule broadcasts a new schedule poll to Nostr relays
func (a *App) CreateSchedule(req models.CreateScheduleRequest) (*models.Schedule, error) {
	acc := a.store.GetAccount()
	if acc.SecKey == "" {
		return nil, errors.New("no active Nostr key found")
	}

	if len(req.Slots) == 0 {
		return nil, errors.New("at least one candidate slot is required")
	}

	if strings.TrimSpace(req.Title) == "" {
		return nil, errors.New("title is required")
	}

	relays := req.Relays
	if len(relays) == 0 {
		relays = a.getActiveRelayURLs()
	}
	req.Relays = relays

	hostName := acc.Name
	if hostName == "" {
		hostName = acc.Npub[:8]
	}

	schedule, err := a.nostrClient.PublishSchedule(a.ctx, acc.SecKey, hostName, req)
	if err != nil {
		return nil, err
	}

	// Save to local host history
	summary := models.ScheduleSummary{
		Naddr:     schedule.Naddr,
		PollID:    schedule.PollID,
		EventID:   schedule.EventID,
		Title:     schedule.Title,
		HostName:  hostName,
		HostNpub:  schedule.HostNpub,
		IsHost:    true,
		SlotCount: len(schedule.Slots),
		VoteCount: 0,
		CreatedAt: schedule.CreatedAt,
	}
	_ = a.store.SaveMySchedule(summary)

	return schedule, nil
}

// SubmitVote submits/updates a response to a schedule
func (a *App) SubmitVote(req models.SubmitVoteRequest) (*models.ParticipantVote, error) {
	acc := a.store.GetAccount()
	if acc.SecKey == "" {
		return nil, errors.New("no active Nostr key found")
	}

	if req.PollID == "" {
		return nil, errors.New("poll ID is required")
	}

	a.mu.RLock()
	schedule, ok := a.schedules[req.PollEventID]
	a.mu.RUnlock()
	if !ok || schedule.PollID != req.PollID || schedule.HostPubKey != req.HostPubKey {
		return nil, errors.New("署名を検証済みの日程を開き直してください")
	}
	req.Relays = schedule.Relays

	if req.ParticipantName == "" {
		if acc.Name != "" {
			req.ParticipantName = acc.Name
		} else {
			req.ParticipantName = acc.Npub[:8]
		}
	}

	vote, err := a.nostrClient.PublishVote(a.ctx, acc.SecKey, req, schedule)
	if err != nil {
		return nil, err
	}

	// Save in participated schedules
	summary := models.ScheduleSummary{
		Naddr:        schedule.Naddr,
		PollID:       req.PollID,
		EventID:      req.PollEventID,
		Title:        "日程調整",
		HostName:     req.HostPubKey,
		IsHost:       req.HostPubKey == acc.PubKey,
		VoteCount:    1,
		CreatedAt:    vote.CreatedAt,
		MyAnswerVote: "answered",
	}
	_ = a.store.SaveParticipatedSchedule(summary)

	// Emit live event to UI
	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "nostr:vote", vote)
	}

	return vote, nil
}

// GetSchedule fetches a schedule and its current votes
func (a *App) GetSchedule(identifier string) (*models.ScheduleWithVotes, error) {
	relays := a.getActiveRelayURLs()
	res, err := a.nostrClient.FetchScheduleWithVotes(a.ctx, relays, identifier, a.store.GetAccount().SecKey)
	if err != nil {
		return nil, err
	}

	a.mu.Lock()
	a.schedules[res.Schedule.EventID] = res.Schedule
	a.mu.Unlock()
	// Update local cache summary
	acc := a.store.GetAccount()
	isHost := res.Schedule.HostPubKey == acc.PubKey
	summary := models.ScheduleSummary{
		Naddr:     res.Schedule.Naddr,
		PollID:    res.Schedule.PollID,
		EventID:   res.Schedule.EventID,
		Title:     res.Schedule.Title,
		HostName:  res.Schedule.HostName,
		HostNpub:  res.Schedule.HostNpub,
		IsHost:    isHost,
		SlotCount: len(res.Schedule.Slots),
		VoteCount: len(res.Votes),
		CreatedAt: res.Schedule.CreatedAt,
	}
	if isHost {
		_ = a.store.SaveMySchedule(summary)
	} else {
		_ = a.store.SaveParticipatedSchedule(summary)
	}

	return res, nil
}

// SubscribeSchedule starts listening for real-time votes
func (a *App) SubscribeSchedule(pollId string, hostPubkey string, eventId string) error {
	a.mu.RLock()
	schedule, ok := a.schedules[eventId]
	a.mu.RUnlock()
	if !ok || schedule.PollID != pollId || schedule.HostPubKey != hostPubkey {
		return errors.New("検証済みの日程がありません")
	}

	a.nostrClient.StartLiveVoteSubscription(a.ctx, schedule.Relays, schedule, a.store.GetAccount().SecKey, func(vote models.ParticipantVote) {
		if a.ctx != nil {
			runtime.EventsEmit(a.ctx, "nostr:vote", vote)
		}
	})
	return nil
}

// UnsubscribeSchedule stops real-time subscription
func (a *App) UnsubscribeSchedule(pollId string) {
	a.nostrClient.StopLiveVoteSubscription(pollId)
}

// GetMySchedules returns list of hosted schedules
func (a *App) GetMySchedules() []models.ScheduleSummary {
	return a.store.GetMySchedules()
}

// GetParticipatedSchedules returns list of participated schedules
func (a *App) GetParticipatedSchedules() []models.ScheduleSummary {
	return a.store.GetParticipatedSchedules()
}

// DeleteScheduleHistory removes a schedule from local list
func (a *App) DeleteScheduleHistory(pollId string) error {
	return a.store.DeleteSchedule(pollId)
}

// ParseNostrIdentifier parses any Nostr ID
func (a *App) ParseNostrIdentifier(input string) (*models.ParsedNostrID, error) {
	return nostr.ParseAnyNostrID(input)
}

func publicAccount(acc models.AccountInfo) models.AccountInfo {
	acc.SecKey = ""
	acc.Nsec = ""
	return acc
}

// Only the explicit key-export action returns a secret to the UI.
func (a *App) ExportPrivateKey() string { return a.store.GetAccount().Nsec }

func (a *App) clearSchedules() {
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, s := range a.schedules {
		kind := s.Kind
		if kind == 0 {
			kind = nostr.KindSchedulePoll
		}
		a.nostrClient.StopLiveVoteSubscription(fmt.Sprintf("%d:%s:%s", kind, s.HostPubKey, s.PollID))
	}
	a.schedules = make(map[string]models.Schedule)
}
