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
import "strings"
import "path/filepath"
import "libsisimai.org/sisimai/v5/siba"

// % go test -tags=fuzz -fuzz=FuzzRise -fuzztime=1m ./message
func FuzzRise(f *testing.F) {
	emailfiles := []string{
		filepath.Join("..", "set-of-emails", "maildir", "bsd", "lhost-opensmtpd-17.eml"),
	}
	for _, e := range emailfiles {
		payload, _ := os.ReadFile(e); if len(payload) > 0 {
			f.Add(string(payload))
		}
	}
	hook := func(arg *siba.CallbackArg0) (map[string]interface{}, error) {
		data := make(map[string]interface{})
		head := []string{"X-Mailer", "Return-Path"}
		for _, e := range head {
			if arg.Payload != nil && len(*arg.Payload) > 0 {
				cb := *arg.Payload
				ce := "\n" + e + ":"
				if j := strings.Index(cb, ce); j > 0 {
					right := cb[j + len(ce):]
					if u := strings.Index(right, "\n"); u > 0 {
						cv := strings.TrimSpace(right[:u])
						data[strings.ToLower(e)] = cv
					}
				}
			}
		}
		data["nekochan"] = []string{"michitsuna", "suzu"}
		return data, nil
	}

	f.Fuzz(func(t *testing.T, mesg string) { _ = Rise(&mesg, hook) })
}

