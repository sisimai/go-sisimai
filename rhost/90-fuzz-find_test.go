//go:build fuzz

// Copyright (C) 2026 azumakuniyuki and sisimai development team, All rights reserved.
// This software is distributed under The BSD 2-Clause License.
package rhost

//  _____         _      __    _               _   
// |_   _|__  ___| |_   / / __| |__   ___  ___| |_ 
//   | |/ _ \/ __| __| / / '__| '_ \ / _ \/ __| __|
//   | |  __/\__ \ |_ / /| |  | | | | (_) \__ \ |_ 
//   |_|\___||___/\__/_/ |_|  |_| |_|\___/|___/\__|
import "testing"
import "libsisimai.org/sisimai/v5/siba"

// % go test -tags=fuzz -fuzz=FuzzRhostFind -fuzztime=1m ./rhost
func FuzzRhostFind(f *testing.F) {
	f.Add(
		/* Action         */ "failed",
		/* Alias          */ "kijitora@example.jp",
		/* Command        */ "AUTH",
		/* DecodedBy      */ "OpenSMTPD",
		/* DeliveryStatus */ "5.7.22",
		/* Destination    */ "gmail.com",
		/* DiagnosticCode */ "Authentication Failure",
		/* DiagnosticType */ "SMTP",
		/* Lhost          */ "localhost",
		/* MessageID      */ "<0123456789@libisimai.org>",
		/* Origin         */ "/root/Maildir/new/2.eml",
		/* Reason         */ "securityerror",
		/* Rhost          */ "aspmx.l.google.com",
		/* ReplyCode      */ "550",
	)

	f.Fuzz(func(t *testing.T, ac, al, co, db, ds, de, dc, dt, lh, mi, or, re, rh, rc string) {
		fa := siba.Fact{
			Action:         ac,
			Alias:          al,
			Command:        co,
			DecodedBy:      db,
			DeliveryStatus: ds,
			Destination:    de,
			DiagnosticCode: dc,
			DiagnosticType: dt,
			Lhost:          lh,
			MessageID:      mi,
			Origin:         or,
			Reason:         re,
			Rhost:          rh,
			ReplyCode:      rc,
		}
		_ = Find(&fa)
	})
}

