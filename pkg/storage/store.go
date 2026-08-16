package storage

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"

	"itustr/pkg/models"
)

type ConfigData struct {
	Account               models.AccountInfo       `json:"account"`
	Relays                []models.RelayInfo       `json:"relays"`
	MySchedules           []models.ScheduleSummary `json:"mySchedules"`
	ParticipatedSchedules []models.ScheduleSummary `json:"participatedSchedules"`
}

type Store struct {
	mu       sync.RWMutex
	filePath string
	data     ConfigData
}

func DefaultRelays() []models.RelayInfo {
	return []models.RelayInfo{
		{URL: "wss://relay.damus.io", Enabled: true, Status: "disconnected"},
		{URL: "wss://nos.lol", Enabled: true, Status: "disconnected"},
		{URL: "wss://relay.nostr.band", Enabled: true, Status: "disconnected"},
		{URL: "wss://yabu.me", Enabled: true, Status: "disconnected"},
		{URL: "wss://relay-jp.nostr.wirednet.jp", Enabled: true, Status: "disconnected"},
		{URL: "wss://r.kojira.io", Enabled: true, Status: "disconnected"},
	}
}

func NewStore() (*Store, error) {
	configDir, err := os.UserConfigDir()
	var filePath string
	if err == nil {
		appDir := filepath.Join(configDir, "itustr")
		_ = os.MkdirAll(appDir, 0755)
		filePath = filepath.Join(appDir, "config.json")
	} else {
		filePath = "itustr_config.json"
	}

	s := &Store{
		filePath: filePath,
		data: ConfigData{
			Relays:                DefaultRelays(),
			MySchedules:           make([]models.ScheduleSummary, 0),
			ParticipatedSchedules: make([]models.ScheduleSummary, 0),
		},
	}

	_ = s.load()
	return s, nil
}

func (s *Store) load() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	bytes, err := os.ReadFile(s.filePath)
	if err != nil {
		return err
	}

	var data ConfigData
	if err := json.Unmarshal(bytes, &data); err != nil {
		return err
	}

	if len(data.Relays) == 0 {
		data.Relays = DefaultRelays()
	}
	if data.MySchedules == nil {
		data.MySchedules = make([]models.ScheduleSummary, 0)
	}
	if data.ParticipatedSchedules == nil {
		data.ParticipatedSchedules = make([]models.ScheduleSummary, 0)
	}

	s.data = data
	return nil
}

func (s *Store) Save() error {
	s.mu.RLock()
	defer s.mu.RUnlock()

	bytes, err := json.MarshalIndent(s.data, "", "  ")
	if err != nil {
		return err
	}

	dir := filepath.Dir(s.filePath)
	_ = os.MkdirAll(dir, 0755)
	return os.WriteFile(s.filePath, bytes, 0644)
}

func (s *Store) GetAccount() models.AccountInfo {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.data.Account
}

func (s *Store) SetAccount(acc models.AccountInfo) error {
	s.mu.Lock()
	s.data.Account = acc
	s.mu.Unlock()
	return s.Save()
}

func (s *Store) GetRelays() []models.RelayInfo {
	s.mu.RLock()
	defer s.mu.RUnlock()
	copied := make([]models.RelayInfo, len(s.data.Relays))
	copy(copied, s.data.Relays)
	return copied
}

func (s *Store) SetRelays(relays []models.RelayInfo) error {
	s.mu.Lock()
	s.data.Relays = relays
	s.mu.Unlock()
	return s.Save()
}

func (s *Store) AddRelay(url string) error {
	s.mu.Lock()
	for _, r := range s.data.Relays {
		if r.URL == url {
			s.mu.Unlock()
			return nil
		}
	}
	s.data.Relays = append(s.data.Relays, models.RelayInfo{
		URL:     url,
		Enabled: true,
		Status:  "disconnected",
	})
	s.mu.Unlock()
	return s.Save()
}

func (s *Store) RemoveRelay(url string) error {
	s.mu.Lock()
	filtered := make([]models.RelayInfo, 0, len(s.data.Relays))
	for _, r := range s.data.Relays {
		if r.URL != url {
			filtered = append(filtered, r)
		}
	}
	s.data.Relays = filtered
	s.mu.Unlock()
	return s.Save()
}

func (s *Store) ToggleRelay(url string, enabled bool) error {
	s.mu.Lock()
	for i := range s.data.Relays {
		if s.data.Relays[i].URL == url {
			s.data.Relays[i].Enabled = enabled
		}
	}
	s.mu.Unlock()
	return s.Save()
}

func (s *Store) SaveMySchedule(summary models.ScheduleSummary) error {
	s.mu.Lock()
	exists := false
	for i, sItem := range s.data.MySchedules {
		if sItem.PollID == summary.PollID {
			s.data.MySchedules[i] = summary
			exists = true
			break
		}
	}
	if !exists {
		s.data.MySchedules = append([]models.ScheduleSummary{summary}, s.data.MySchedules...)
	}
	s.mu.Unlock()
	return s.Save()
}

func (s *Store) SaveParticipatedSchedule(summary models.ScheduleSummary) error {
	s.mu.Lock()
	exists := false
	for i, sItem := range s.data.ParticipatedSchedules {
		if sItem.PollID == summary.PollID {
			s.data.ParticipatedSchedules[i] = summary
			exists = true
			break
		}
	}
	if !exists {
		s.data.ParticipatedSchedules = append([]models.ScheduleSummary{summary}, s.data.ParticipatedSchedules...)
	}
	s.mu.Unlock()
	return s.Save()
}

func (s *Store) GetMySchedules() []models.ScheduleSummary {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.data.MySchedules
}

func (s *Store) GetParticipatedSchedules() []models.ScheduleSummary {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.data.ParticipatedSchedules
}

func (s *Store) DeleteSchedule(pollId string) error {
	s.mu.Lock()
	myFiltered := make([]models.ScheduleSummary, 0, len(s.data.MySchedules))
	for _, sItem := range s.data.MySchedules {
		if sItem.PollID != pollId {
			myFiltered = append(myFiltered, sItem)
		}
	}
	s.data.MySchedules = myFiltered

	partFiltered := make([]models.ScheduleSummary, 0, len(s.data.ParticipatedSchedules))
	for _, sItem := range s.data.ParticipatedSchedules {
		if sItem.PollID != pollId {
			partFiltered = append(partFiltered, sItem)
		}
	}
	s.data.ParticipatedSchedules = partFiltered
	s.mu.Unlock()
	return s.Save()
}
