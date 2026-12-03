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
import "path/filepath"

// % go test -tags=fuzz -fuzz=FuzzRise -fuzztime=1m ./mail
func FuzzRise(f *testing.F) {
	emailfiles := []string{
		filepath.Join("..", "set-of-emails", "maildir", "bsd", "lhost-opensmtpd-17.eml"),
		"STDIN",
		"neko\nnyaan",
		"/dev/null",
	}

	for _, e := range emailfiles { f.Add(e + "\n") }
	f.Fuzz(func(t *testing.T, path string) { _, _ = Rise(path) })
}

