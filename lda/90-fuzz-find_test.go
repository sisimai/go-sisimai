//go:build fuzz

// Copyright (C) 2026 azumakuniyuki and sisimai development team, All rights reserved.
// This software is distributed under The BSD 2-Clause License.
package lda

//  _____         _      ___     ____    _    
// |_   _|__  ___| |_   / / |   |  _ \  / \   
//   | |/ _ \/ __| __| / /| |   | | | |/ _ \  
//   | |  __/\__ \ |_ / / | |___| |_| / ___ \ 
//   |_|\___||___/\__/_/  |_____|____/_/   \_\
import "testing"
import "libsisimai.org/sisimai/v5/siba"

// % go test -tags=fuzz -fuzz=FuzzFind -fuzztime=1m ./lda
func FuzzFind(f *testing.F) {
	f.Add(
		/* Action         */ "failed",
		/* Alias          */ "kijitora@example.jp",
		/* Command        */ "DATA",
		/* DecodedBy      */ "Postfix",
		/* DeliveryStatus */ "5.1.1",
		/* DiagnosticCode */ `procmail: Couldn't create "/var/spool/mail/neko" id: r.example.org: No such user`,
		/* DiagnosticType */ "X-UNIX",
		/* Lhost          */ "p351355.pool.example.ne.jp",
		/* MessageID      */ "<0123456789@libisimai.org>",
		/* Origin         */ "set-of-emails/maildir/bsd/lhost-postfix-01.eml",
		/* Reason         */ "mailererror",
		/* Rhost          */ "mx2.example.org",
		/* ReplyCode      */ "",
	)

	f.Fuzz(func(t *testing.T, ac, al, co, db, ds, dc, dt, lh, mi, or, re, rh, rc string) {
		fa := siba.Fact{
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
		_ = Find(&fa)
	})
}

