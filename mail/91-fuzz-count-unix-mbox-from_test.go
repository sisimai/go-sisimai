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

// % go test -tags=fuzz -fuzz=FuzzCountUnixMboxFrom -fuzztime=1m ./mail
func FuzzCountUnixMboxFrom(f *testing.F) {
	emailfiles := filepath.Join("..", "set-of-emails", "mailbox", "mbox-1")
	payload, _ := os.ReadFile(emailfiles); if len(payload) > 0 {
		message := string(payload)
		f.Add(message)
		f.Fuzz(func(t *testing.T, mesg string) { _ = countUnixMboxFrom(&message) })
	}
}

