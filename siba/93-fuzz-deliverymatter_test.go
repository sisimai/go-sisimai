//go:build fuzz

// Copyright (C) 2026 azumakuniyuki and sisimai development team, All rights reserved.
// This software is distributed under The BSD 2-Clause License.
package siba

//  _____         _      __   _ _             ____       _ _                      __  __       _   _            
// |_   _|__  ___| |_   / /__(_) |__   __ _  |  _ \  ___| (_)_   _____ _ __ _   _|  \/  | __ _| |_| |_ ___ _ __ 
//   | |/ _ \/ __| __| / / __| | '_ \ / _` | | | | |/ _ \ | \ \ / / _ \ '__| | | | |\/| |/ _` | __| __/ _ \ '__|
//   | |  __/\__ \ |_ / /\__ \ | |_) | (_| |_| |_| |  __/ | |\ V /  __/ |  | |_| | |  | | (_| | |_| ||  __/ |   
//   |_|\___||___/\__/_/ |___/_|_.__/ \__,_(_)____/ \___|_|_| \_/ \___|_|   \__, |_|  |_|\__,_|\__|\__\___|_|   
//                                                                          |___/                               
import "testing"

// % go test -tags=fuzz -fuzz=FuzzDeliveryMatterSelect -fuzztime=1m ./siba
func FuzzDeliveryMatterSelect(f *testing.F) {
	f.Add(
		/* Action    */ "failed",
		/* Agent     */ "X9",
		/* Command   */ "DATA",
		/* Date      */ "Thu, 1 Apr 2022 18:30:22 +0900",
		/* Diagnosis */ "Mailbox Full",
		/* Lhost     */ "[127.0.0.1]",
		/* Reason    */ "Nyaan?",
		/* Recipient */ "kijitora@libsisimai.org",
		/* ReplyCode */ "422",
		/* Rhost     */ "mx2.example.org",
		/* Spec      */ "SMTP",
		/* Status    */ "4.2.2",
	)
	f.Fuzz(func(t *testing.T, ac, ag, co, da, di, lh, re, rc, rp, rh, sp, st string) {
		de := &DeliveryMatter{
			Action:    ac,
			Agent:     ag,
			Command:   co,
			Date:      da,
			Diagnosis: di,
			Lhost:     lh,
			Reason:    re,
			Recipient: rc,
			ReplyCode: rp,
			Rhost:     rh,
			Spec:      sp,
			Status:    st,
		}
		_ = de.Select("recipient")
	})
}

// % go test -tags=fuzz -fuzz=FuzzDeliveryMatterUpdate -fuzztime=1m ./siba
func FuzzDeliveryMatterUpdate(f *testing.F) {
	f.Add(
		/* Action    */ "failed",
		/* Agent     */ "X8",
		/* Command   */ "RCPT",
		/* Date      */ "Thu, 1 Apr 2022 18:30:22 +0900",
		/* Diagnosis */ "User Unknown",
		/* Lhost     */ "localhost",
		/* Reason    */ "Nyaan?",
		/* Recipient */ "kijitora@libsisimai.org",
		/* ReplyCode */ "550",
		/* Rhost     */ "mx1.example.org",
		/* Spec      */ "SMTP",
		/* Status    */ "5.1.1",
	)
	f.Fuzz(func(t *testing.T, ac, ag, co, da, di, lh, re, rc, rp, rh, sp, st string) {
		de := &DeliveryMatter{
			Action:    ac,
			Agent:     ag,
			Command:   co,
			Date:      da,
			Diagnosis: di,
			Lhost:     lh,
			Reason:    re,
			Recipient: rc,
			ReplyCode: rp,
			Rhost:     rh,
			Spec:      sp,
			Status:    st,
		}
		_ = de.Update("recipient", "neko@libsisimai.org")
	})
}

// % go test -tags=fuzz -fuzz=FuzzDeliveryMatterAsRFC1894 -fuzztime=1m ./siba
func FuzzDeliveryMatterAsRFC1894(f *testing.F) {
	f.Add(
		/* Action    */ "failed",
		/* Agent     */ "X8",
		/* Command   */ "RCPT",
		/* Date      */ "Thu, 1 Apr 2022 18:30:22 +0900",
		/* Diagnosis */ "User Unknown",
		/* Lhost     */ "localhost",
		/* Reason    */ "Nyaan?",
		/* Recipient */ "kijitora@libsisimai.org",
		/* ReplyCode */ "550",
		/* Rhost     */ "mx1.example.org",
		/* Spec      */ "SMTP",
		/* Status    */ "5.1.1",
	)
	f.Fuzz(func(t *testing.T, ac, ag, co, da, di, lh, re, rc, rp, rh, sp, st string) {
		de := &DeliveryMatter{
			Action:    ac,
			Agent:     ag,
			Command:   co,
			Date:      da,
			Diagnosis: di,
			Lhost:     lh,
			Reason:    re,
			Recipient: rc,
			ReplyCode: rp,
			Rhost:     rh,
			Spec:      sp,
			Status:    st,
		}
		_ = de.AsRFC1894("action")
	})
}

