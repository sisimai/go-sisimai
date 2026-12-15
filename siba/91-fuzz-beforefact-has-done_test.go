//go:build fuzz

// Copyright (C) 2026 azumakuniyuki and sisimai development team, All rights reserved.
// This software is distributed under The BSD 2-Clause License.
package siba

//  _____         _      __   _ _             ____        __                _____          _   
// |_   _|__  ___| |_   / /__(_) |__   __ _  | __ )  ___ / _| ___  _ __ ___|  ___|_ _  ___| |_ 
//   | |/ _ \/ __| __| / / __| | '_ \ / _` | |  _ \ / _ \ |_ / _ \| '__/ _ \ |_ / _` |/ __| __|
//   | |  __/\__ \ |_ / /\__ \ | |_) | (_| |_| |_) |  __/  _| (_) | | |  __/  _| (_| | (__| |_ 
//   |_|\___||___/\__/_/ |___/_|_.__/ \__,_(_)____/ \___|_|  \___/|_|  \___|_|  \__,_|\___|\__|

import "testing"
import "libsisimai.org/sisimai/v5/eb"

// % go test -tags=fuzz -fuzz=FuzzBeforeFactHasDone -fuzztime=1m ./siba
func FuzzBeforeFactHasDone(f *testing.F) {
	f.Add("From <mailer-daemon@example.jp>", "Delivery Failure", "Sorry, the email delivery failed", "<postmaster@example.org>")
	f.Add("", "", "", "")
	f.Fuzz(func(t *testing.T, s, h, p, r string) {
		bf := &BeforeFact{
			Sender:  s,
			Headers: map[string][]string{"Subject": []string{h}},
			Payload: p,
			RFC822:  map[string][]string{"To": []string{r}},
			Digest:  []DeliveryMatter{DeliveryMatter{Action: eb.AeFAIL}},
			Catch:   nil,
			Errors:  []NotDecoded{*(MakeNotDecoded("Test message", true))},
		}
		_ = bf.HasDone()
	})
}

