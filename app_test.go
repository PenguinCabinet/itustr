package main

import (
	"errors"
	"itustr/pkg/models"
	"testing"
)

func TestPublicAccountNeverIncludesSecret(t *testing.T) {
	acc := models.AccountInfo{PubKey: "public", SecKey: "secret", Nsec: "nsec-secret", Name: "Name"}
	public := publicAccount(acc)
	if public.SecKey != "" || public.Nsec != "" || public.PubKey != "public" {
		t.Fatal("ordinary API leaks secret")
	}
	if acc.SecKey != "secret" {
		t.Fatal("redaction changed signing identity")
	}
}

func TestStartupFailureDoesNotExposeAnIdentity(t *testing.T) {
	a := NewApp()
	a.startupError = errors.New("cannot decrypt")
	acc, err := a.GetAccount()
	if err == nil || acc.PubKey != "" || acc.SecKey != "" {
		t.Fatal("failed startup exposed identity")
	}
}
