//go:build windows

package storage

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	gonostr "github.com/nbd-wtf/go-nostr"
	"itustr/pkg/models"
)

func TestProtectedConfigRoundTripAndTampering(t *testing.T) {
	secret := gonostr.GeneratePrivateKey()
	pub, _ := gonostr.GetPublicKey(secret)
	path := filepath.Join(t.TempDir(), "config.json")
	s := &Store{filePath: path, data: ConfigData{Account: models.AccountInfo{SecKey: secret, PubKey: pub}, MySchedules: []models.ScheduleSummary{{Title: "Confidential meeting"}}}}
	if err := s.Save(); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(raw, []byte(secret)) || bytes.Contains(raw, []byte("Confidential meeting")) {
		t.Fatal("plaintext stored")
	}
	restored := &Store{filePath: path}
	if err := restored.load(); err != nil {
		t.Fatal(err)
	}
	if restored.data.Account.SecKey != secret || restored.data.Account.Npub == "" {
		t.Fatal("identity not restored")
	}
	// A second save replaces the file without losing the existing identity.
	if err := restored.Save(); err != nil {
		t.Fatal(err)
	}
	raw[len(raw)-10] ^= 1
	if err := os.WriteFile(path, raw, 0600); err != nil {
		t.Fatal(err)
	}
	if err := restored.load(); err == nil {
		t.Fatal("tampering silently accepted")
	}
	if restored.data.Account.SecKey != secret {
		t.Fatal("failed load replaced active key")
	}
}

func TestLegacyMigrationPreservesKeyAndEmptyRelays(t *testing.T) {
	secret := gonostr.GeneratePrivateKey()
	pub, _ := gonostr.GetPublicKey(secret)
	path := filepath.Join(t.TempDir(), "config.json")
	legacy := ConfigData{Account: models.AccountInfo{SecKey: secret, PubKey: pub}, Relays: []models.RelayInfo{}}
	raw, _ := json.Marshal(legacy)
	os.WriteFile(path, raw, 0600)
	s := &Store{filePath: path}
	if err := s.load(); err != nil {
		t.Fatal(err)
	}
	if len(s.data.Relays) != 0 {
		t.Fatal("disabled relays replaced by defaults")
	}
	if err := s.Save(); err != nil {
		t.Fatal(err)
	}
	after, _ := os.ReadFile(path)
	if bytes.Contains(after, []byte(secret)) {
		t.Fatal("migration left plaintext key")
	}
	next := &Store{filePath: path}
	if err := next.load(); err != nil {
		t.Fatal(err)
	}
	if next.data.Account.SecKey != secret {
		t.Fatal("migration changed identity")
	}
}

func TestInvalidExistingConfigCannotReplaceIdentity(t *testing.T) {
	for _, raw := range []string{`{}`, `{"account":{"seckey":"` + string(bytes.Repeat([]byte("0"), 64)) + `"}}`, `not json`} {
		path := filepath.Join(t.TempDir(), "config.json")
		os.WriteFile(path, []byte(raw), 0600)
		s := &Store{filePath: path, data: ConfigData{Account: models.AccountInfo{SecKey: "existing identity"}}}
		if err := s.load(); err == nil {
			t.Fatal("invalid existing config accepted")
		}
		after, _ := os.ReadFile(path)
		if string(after) != raw || s.data.Account.SecKey != "existing identity" {
			t.Fatal("failed load changed data")
		}
	}
}
