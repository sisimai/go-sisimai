/go:build fuzz

// Copyright (C) 2026 azumakuniyuki and sisimai development team, All rights reserved.
// This software is distributed under The BSD 2-Clause License.
package fact

//  _____         _      _______          _   
// |_   _|__  ___| |_   / /  ___|_ _  ___| |_ 
//   | |/ _ \/ __| __| / /| |_ / _` |/ __| __|
//   | |  __/\__ \ |_ / / |  _| (_| | (__| |_ 
//   |_|\___||___/\__/_/  |_|  \__,_|\___|\__|
import "testing"
import "os"
import "strings"
import "path/filepath"
import "libsisimai.org/sisimai/v5/siba"

// % go test -tags=fuzz -fuzz=FuzzRise -fuzztime=1m ./fact
func FuzzRise(f *testing.F) {
	emailfiles := []string{
		filepath.Join("..", "set-of-emails", "maildir", "bsd", "lhost-opensmtpd-17.eml"),
		filepath.Join("..", "set-of-emails", "maildir", "bsd", "rfc3464-17.eml"),
		filepath.Join("..", "set-of-emails", "maildir", "bsd", "rfc3834-05.eml"),
		filepath.Join("..", "set-of-emails", "maildir", "bsd", "arf-17.eml"),
	}
	for _, e := range emailfiles {
		payload, _ := os.ReadFile(e); if len(payload) > 0 {
			f.Add(string(payload), e)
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
	args := siba.DecodingArgs{Callback0: hook, Delivered: true, Vacation: true}

	f.Fuzz(func(t *testing.T, mesg, path string) {
		_, _ = Rise(&mesg, path, &args) 
	})
}

