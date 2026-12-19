//go:build fuzz

// Copyright (C) 2026 azumakuniyuki and sisimai development team, All rights reserved.
// This software is distributed under The BSD 2-Clause License.
package siba

//  _____         _      __   _ _             _____          _   
// |_   _|__  ___| |_   / /__(_) |__   __ _  |  ___|_ _  ___| |_ 
//   | |/ _ \/ __| __| / / __| | '_ \ / _` | | |_ / _` |/ __| __|
//   | |  __/\__ \ |_ / /\__ \ | |_) | (_| |_|  _| (_| | (__| |_ 
//   |_|\___||___/\__/_/ |___/_|_.__/ \__,_(_)_|  \__,_|\___|\__|
import "testing"

// % go test -tags=fuzz -fuzz=FuzzFactMarshalJSON -fuzztime=1m ./siba
func FuzzFactMarshalJSON(f *testing.F) {
	f.Add(
		/* Action         */ "failed",
		/* Alias          */ "kijitora@example.jp",
		/* Command        */ "AUTH",
		/* DecodedBy      */ "OpenSMTPD",
		/* DeliveryStatus */ "5.7.22",
		/* DiagnosticCode */ "Authentication Failure",
		/* DiagnosticType */ "SMTP",
		/* Lhost          */ "localhost",
		/* MessageID      */ "<0123456789@libisimai.org>",
		/* Origin         */ "/root/Maildir/new/2.eml",
		/* Reason         */ "securityerror",
		/* Rhost          */ "mx2.example.org",
		/* ReplyCode      */ "550",
	)

	f.Fuzz(func(t *testing.T, ac, al, co, db, ds, dc, dt, lh, mi, or, re, rh, rc string) {
		fa := Fact{
			Action:         ac,
			Alias:          al,
			Command:        co,
			DecodedBy:      db,
			DeliveryStatus: ds,
			DiagnosticCode: dc,
			DiagnosticType: dt,
			Lhost:          lh,
			MessageID:      mi,
			Origin:         or,
			Reason:         re,
			Rhost:          rh,
			ReplyCode:      rc,
		}
		_, _ = fa.MarshalJSON()
	})
}

// % go test -tags=fuzz -fuzz=FuzzFactDump -fuzztime=1m ./siba
func FuzzFactDump(f *testing.F) {
	f.Add(
		/* Action         */ "failed",
		/* Alias          */ "kijitora@example.jp",
		/* Command        */ "AUTH",
		/* DecodedBy      */ "OpenSMTPD",
		/* DeliveryStatus */ "5.7.22",
		/* DiagnosticCode */ "Authentication Failure",
		/* DiagnosticType */ "SMTP",
		/* Lhost          */ "localhost",
		/* MessageID      */ "<0123456789@libisimai.org>",
		/* Origin         */ "/root/Maildir/new/2.eml",
		/* Reason         */ "securityerror",
		/* Rhost          */ "mx2.example.org",
		/* ReplyCode      */ "550",
	)

	f.Fuzz(func(t *testing.T, ac, al, co, db, ds, dc, dt, lh, mi, or, re, rh, rc string) {
		fa := Fact{
			Action:         ac,
			Alias:          al,
			Command:        co,
			DecodedBy:      db,
			DeliveryStatus: ds,
			DiagnosticCode: dc,
			DiagnosticType: dt,
			Lhost:          lh,
			MessageID:      mi,
			Origin:         or,
			Reason:         re,
			Rhost:          rh,
			ReplyCode:      rc,
		}
		_, _ = fa.Dump()
	})
}

