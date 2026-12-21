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

func callReturnedBy(f *testing.F, v, x string) {
	f.Add(
		/* Action         */ "failed",
		/* Alias          */ "kijitora@example.jp",
		/* Command        */ "AUTH",
		/* DecodedBy      */ "OpenSMTPD",
		/* DeliveryStatus */ "5.7.22",
		/* Destination    */ x,
		/* DiagnosticCode */ "Authentication Failure",
		/* DiagnosticType */ "SMTP",
		/* Lhost          */ "localhost",
		/* MessageID      */ "<0123456789@libisimai.org>",
		/* Origin         */ "/root/Maildir/new/2.eml",
		/* Reason         */ "securityerror",
		/* Rhost          */ x,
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
		_ = ReturnedBy[v](&fa)
	})
}

// % go test -tags=fuzz -fuzz=FuzzReturnedByAol -fuzztime=1m ./rhost
func FuzzReturnedByAol(f *testing.F) { callReturnedBy(f, "Aol", "omr-a015e.mx.aol.com") }

// % go test -tags=fuzz -fuzz=FuzzReturnedByApple -fuzztime=1m ./rhost
func FuzzReturnedByApple(f *testing.F) { callReturnedBy(f, "Apple", "mx1.mail.icloud.com") }

// % go test -tags=fuzz -fuzz=FuzzReturnedByCloudflare -fuzztime=1m ./rhost
func FuzzReturnedByCloudflare(f *testing.F) { callReturnedBy(f, "Cloudflare", "route3.mx.cloudflare.net") }

// % go test -tags=fuzz -fuzz=FuzzReturnedByFacebook -fuzztime=1m ./rhost
func FuzzReturnedByFacebook(f *testing.F) { callReturnedBy(f, "Facebook", "smtpout001-bnc.ash2.facebook.com") }

// % go test -tags=fuzz -fuzz=FuzzReturnedByFrancePTT -fuzztime=1m ./rhost
func FuzzReturnedByFrancePTT(f *testing.F) { callReturnedBy(f, "FrancePTT", "smtp-in.orange.fr") }

// % go test -tags=fuzz -fuzz=FuzzReturnedByGSuite -fuzztime=1m ./rhost
func FuzzReturnedByGSuite(f *testing.F) { callReturnedBy(f, "GSuite", "googlemail.com") }

// % go test -tags=fuzz -fuzz=FuzzReturnedByGoDaddy -fuzztime=1m ./rhost
func FuzzReturnedByGoDaddy(f *testing.F) { callReturnedBy(f, "GoDaddy", "neko-smtp-02-22.prod.cats.secureserver.net") }

// % go test -tags=fuzz -fuzz=FuzzReturnedByGoogle -fuzztime=1m ./rhost
func FuzzReturnedByGoogle(f *testing.F) { callReturnedBy(f, "Google", "gmail-smtp-in.l.google.com") }

// % go test -tags=fuzz -fuzz=FuzzReturnedByIUA -fuzztime=1m ./rhost
func FuzzReturnedByIUA(f *testing.F) { callReturnedBy(f, "IUA", "mx3.email.ua") }

// % go test -tags=fuzz -fuzz=FuzzReturnedByKDDI -fuzztime=1m ./rhost
func FuzzReturnedByKDDI(f *testing.F) { callReturnedBy(f, "KDDI", "lsean.ezweb.ne.jp") }

// % go test -tags=fuzz -fuzz=FuzzReturnedByMicrosoft -fuzztime=1m ./rhost
func FuzzReturnedByMicrosoft(f *testing.F) { callReturnedBy(f, "Microsoft", "neko220022.namprd22.prod.outlook.com") }

// % go test -tags=fuzz -fuzz=FuzzReturnedByMimecast -fuzztime=1m ./rhost
func FuzzReturnedByMimecast(f *testing.F) { callReturnedBy(f, "Mimecast", "us-smtp-inbound-delivery-0.mimecast.com") }

// % go test -tags=fuzz -fuzz=FuzzReturnedByNTTDOCOMO -fuzztime=1m ./rhost
func FuzzReturnedByNTTDOCOMO(f *testing.F) { callReturnedBy(f, "NTTDOCOMO", "mfsmax.docomo.ne.jp") }

// % go test -tags=fuzz -fuzz=FuzzReturnedByOutlook -fuzztime=1m ./rhost
func FuzzReturnedByOutlook(f *testing.F) { callReturnedBy(f, "Outlook", "BLU004-OMC3S20.o.hotmail.com") }

// % go test -tags=fuzz -fuzz=FuzzReturnedBySpectrum -fuzztime=1m ./rhost
func FuzzReturnedBySpectrum(f *testing.F) { callReturnedBy(f, "Spectrum", "charter.net") }

// % go test -tags=fuzz -fuzz=FuzzReturnedByTencent -fuzztime=1m ./rhost
func FuzzReturnedByTencent(f *testing.F) { callReturnedBy(f, "Tencent", "mx3.qq.com") }

// % go test -tags=fuzz -fuzz=FuzzReturnedByYahooInc -fuzztime=1m ./rhost
func FuzzReturnedByYahooInc(f *testing.F) { callReturnedBy(f, "YahooInc", "mta6.am0.yahoodns.net") }

// % go test -tags=fuzz -fuzz=FuzzReturnedByZoho -fuzztime=1m ./rhost
func FuzzReturnedByZoho(f *testing.F) { callReturnedBy(f, "Zoho", "smtpin.zoho.com") }

