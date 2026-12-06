//go:build fuzz

// Copyright (C) 2026 azumakuniyuki and sisimai development team, All rights reserved.
// This software is distributed under The BSD 2-Clause License.
package message

//  _____         _      __                                        
// |_   _|__  ___| |_   / / __ ___   ___  ___ ___  __ _  __ _  ___ 
//   | |/ _ \/ __| __| / / '_ ` _ \ / _ \/ __/ __|/ _` |/ _` |/ _ \
//   | |  __/\__ \ |_ / /| | | | | |  __/\__ \__ \ (_| | (_| |  __/
//   |_|\___||___/\__/_/ |_| |_| |_|\___||___/___/\__,_|\__, |\___|
//                                                      |___/      
import "testing"
import "os"
import "path/filepath"

// % go test -tags=fuzz -fuzz=FuzzTidy -fuzztime=1m ./message
func FuzzTidy(f *testing.F) {
	emailfiles := []string{
		filepath.Join("..", "set-of-emails", "maildir", "bsd", "lhost-postfix-17.eml"),
	}
	for _, e := range emailfiles {
		payload, _ := os.ReadFile(e); if len(payload) > 0 {
			f.Add(string(payload))
		}
	}
	f.Fuzz(func(t *testing.T, head string) { _ = tidy(&head) })
}

