//go:build fuzz

// Copyright (C) 2026 azumakuniyuki and sisimai development team, All rights reserved.
// This software is distributed under The BSD 2-Clause License.
package fact

//  _____         _      _______          _   
// |_   _|__  ___| |_   / /  ___|_ _  ___| |_ 
//   | |/ _ \/ __| __| / /| |_ / _` |/ __| __|
//   | |  __/\__ \ |_ / / |  _| (_| | (__| |_ 
//   |_|\___||___/\__/_/  |_|  \__,_|\___|\__|
import "testing"

// % go test -tags=fuzz -fuzz=FuzzToken -fuzztime=1m ./fact
func FuzzToken(f *testing.F) {
	f.Add("rui@example.jp", "michitsuna@libsisimai.org", 1)
	f.Add("mailer-daemon", "root", -1)
	f.Fuzz(func(t *testing.T, from, rcpt string, time int) {
		_ = token(from, rcpt, time)
	})
}

