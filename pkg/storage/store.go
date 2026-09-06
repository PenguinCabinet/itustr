package storage

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"github.com/btcsuite/btcd/btcec/v2"
	gonostr "github.com/nbd-wtf/go-nostr"
	"github.com/nbd-wtf/go-nostr/nip19"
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
		if err := os.MkdirAll(appDir, 0700); err != nil {
			return nil, err
		}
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

	if err := s.load(); err != nil && !os.IsNotExist(err) {
		return nil, fmt.Errorf("設定を読み込めません。既存の鍵を保護するため起動を停止しました: %w", err)
	}
	if s.data.Account.SecKey != "" {
		if err := s.Save(); err != nil {
			return nil, err
		}
	}
	return s, nil
}

func (s *Store) load() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	bytesData, err := os.ReadFile(s.filePath)
	if err != nil {
		return err
	}

	if bytes.HasPrefix(bytesData, []byte("ITUSTR-PROTECTED-1\n")) {
		bytesData, err = unprotect(bytesData[len("ITUSTR-PROTECTED-1\n"):])
		if err != nil {
			return err
		}
	}
	var data ConfigData
	if err := json.Unmarshal(bytesData, &data); err != nil {
		return err
	}
	keyBytes, keyErr := hex.DecodeString(data.Account.SecKey)
	var scalar btcec.ModNScalar
	if keyErr != nil || len(keyBytes) != 32 || scalar.SetByteSlice(keyBytes) || scalar.IsZero() {
		return fmt.Errorf("設定に有効な秘密鍵がありません。既存ファイルを上書きしません")
	}

	if data.Relays == nil {
		data.Relays = DefaultRelays()
	}
	if data.MySchedules == nil {
		data.MySchedules = make([]models.ScheduleSummary, 0)
	}
	if data.ParticipatedSchedules == nil {
		data.ParticipatedSchedules = make([]models.ScheduleSummary, 0)
	}

	if data.Account.SecKey != "" {
		pub, err := gonostr.GetPublicKey(data.Account.SecKey)
		if err != nil || (data.Account.PubKey != "" && pub != data.Account.PubKey) {
			return fmt.Errorf("保存された鍵が不正です")
		}
		data.Account.PubKey = pub
		data.Account.Npub, _ = nip19.EncodePublicKey(pub)
		data.Account.Nsec, _ = nip19.EncodePrivateKey(data.Account.SecKey)
	}
	s.data = data
	return nil
}

func (s *Store) Save() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	plain, err := json.MarshalIndent(s.data, "", "  ")
	if err != nil {
		return err
	}

	encrypted, err := protect(plain)
	if err != nil {
		return err
	}
	dir := filepath.Dir(s.filePath)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".itustr-*.tmp")
	if err != nil {
		return err
	}
	name := f.Name()
	defer os.Remove(name)
	if err := f.Chmod(0600); err != nil {
		f.Close()
		return err
	}
	if _, err := f.Write(append([]byte("ITUSTR-PROTECTED-1\n"), encrypted...)); err != nil {
		f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(name, s.filePath)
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
		if sItem.EventID == summary.EventID {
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
		if sItem.EventID == summary.EventID {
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
		if sItem.EventID != pollId {
			myFiltered = append(myFiltered, sItem)
		}
	}
	s.data.MySchedules = myFiltered

	partFiltered := make([]models.ScheduleSummary, 0, len(s.data.ParticipatedSchedules))
	for _, sItem := range s.data.ParticipatedSchedules {
		if sItem.EventID != pollId {
			partFiltered = append(partFiltered, sItem)
		}
	}
	s.data.ParticipatedSchedules = partFiltered
	s.mu.Unlock()
	return s.Save()
}
