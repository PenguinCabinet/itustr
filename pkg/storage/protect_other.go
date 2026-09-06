//go:build !windows

package storage

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"github.com/zalando/go-keyring"
)

func storageCipher(create bool) (cipher.AEAD, error) {
	secret, err := keyring.Get("itustr", "config-encryption-v1")
	if errors.Is(err, keyring.ErrNotFound) && create {
		key := make([]byte, 32)
		if _, err = rand.Read(key); err != nil {
			return nil, err
		}
		secret = hex.EncodeToString(key)
		err = keyring.Set("itustr", "config-encryption-v1", secret)
	}
	if err != nil {
		return nil, fmt.Errorf("OSの鍵保管庫を解除してください（平文保存は行いません）: %w", err)
	}
	key, err := hex.DecodeString(secret)
	if err != nil || len(key) != 32 {
		return nil, errors.New("保存用の鍵が不正です")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

func protect(data []byte) ([]byte, error) {
	aead, err := storageCipher(true)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	return aead.Seal(nonce, nonce, data, []byte("itustr-config-v1")), nil
}

func unprotect(data []byte) ([]byte, error) {
	aead, err := storageCipher(false)
	if err != nil {
		return nil, err
	}
	if len(data) < aead.NonceSize() {
		return nil, errors.New("設定ファイルが破損しています")
	}
	return aead.Open(nil, data[:aead.NonceSize()], data[aead.NonceSize():], []byte("itustr-config-v1"))
}
