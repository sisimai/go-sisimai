//go:build fuzz

// Copyright (C) 2026 azumakuniyuki and sisimai development team, All rights reserved.
// This software is distributed under The BSD 2-Clause License.
package mail

//  _____         _      __               _ _ 
// |_   _|__  ___| |_   / / __ ___   __ _(_) |
//   | |/ _ \/ __| __| / / '_ ` _ \ / _` | | |
//   | |  __/\__ \ |_ / /| | | | | | (_| | | |
//   |_|\___||___/\__/_/ |_| |_| |_|\__,_|_|_|
import "testing"
import "os"
import "path/filepath"

// % go test -tags=fuzz -fuzz=FuzzReadMailbox -fuzztime=1m ./mail
func FuzzReadMailbox(f *testing.F) {
	emailfiles := []string{
		filepath.Join("..", "set-of-emails", "mailbox", "mbox-1"),
		filepath.Join("..", "set-of-emails", "mailbox", "size-2"),
	}
	for _, e := range emailfiles {
		payload, _ := os.ReadFile(e); if len(payload) > 0 {
			f.Add(string(payload))
		}
	}

	f.Fuzz(func(t *testing.T, mesg string) {
		if mesg == "" { return }

		tempDir := t.TempDir()
		tempEml := filepath.Join(tempDir, "var-spool-mail-root-for-test.mbox")
		if meow := os.WriteFile(tempEml, []byte(mesg), 0600); meow != nil { return }
		mbox, _ := Rise(tempEml); if mbox == nil { return }
		for { if v, e := mbox.Read(); v == nil || e != nil { break } }
	})
}

// % go test -tags=fuzz -fuzz=FuzzReadMaildir -fuzztime=1m ./mail
func FuzzReadMaildir(f *testing.F) {
	emailfiles := []string{
		filepath.Join("..", "set-of-emails", "maildir", "bsd", "lhost-opensmtpd-17.eml"),
		filepath.Join("..", "set-of-emails", "maildir", "bsd", "lhost-sendmail-22.eml"),
	}
	for _, e := range emailfiles {
		if payload, err := os.ReadFile(e); err == nil && len(payload) > 0 {
			f.Add(string(payload))
		}
	}

	f.Fuzz(func(t *testing.T, mesg string) {
		if mesg == "" { return }

		tempDir := t.TempDir()
		tempCur := filepath.Join(tempDir, "cur")
		if meow := os.MkdirAll(tempCur, 0755); meow != nil { return }
		tempEml := filepath.Join(tempCur, "0123456789.NEKO-NYAAN-CAT.localhost:2,S")
		if meow := os.WriteFile(tempEml, []byte(mesg), 0600); meow != nil { return }
		emlf, _ := Rise(tempCur); if emlf == nil { return }
		for {
			v, e := emlf.Read(); if e != nil || v == nil { break }
		}
	})
}

// % go test -tags=fuzz -fuzz=FuzzReadMemory -fuzztime=1m ./mail
func FuzzReadMemory(f *testing.F) {
	emailfiles := []string{
		filepath.Join("..", "set-of-emails", "mailbox", "mbox-1"),
	}
	payload, _ := os.ReadFile(emailfiles[0]); if len(payload) > 0 { f.Add(string(payload)) }

	f.Fuzz(func(t *testing.T, mesg string) {
		if mesg == "" { return }
		data, _ := Rise(string(payload)); if data == nil { return }
		for { if v, e := data.Read(); v == nil || e != nil { break } }
	})
}

// % go test -tags=fuzz -fuzz=FuzzSetNewLine -fuzztime=1m ./mail
func FuzzSetNewLine(f *testing.F) {
	emailfiles := []string{
		filepath.Join("..", "set-of-emails", "mailbox", "mbox-1"),
	}
	payload, _ := os.ReadFile(emailfiles[0]); if len(payload) > 0 { f.Add(string(payload)) }

	f.Fuzz(func(t *testing.T, mesg string) {
		if mesg == "" { return }
		data, _ := Rise(string(payload)); if data == nil { return }
		data.setNewLine()
	})
}

