//go:build fuzz

// Copyright (C) 2026 azumakuniyuki and sisimai development team, All rights reserved.
// This software is distributed under The BSD 2-Clause License.
//  _____         _      ______  _____ ____ ____   ___  _  _  ____  
// |_   _|__  ___| |_   / /  _ \|  ___/ ___|___ \ / _ \| || || ___| 
//   | |/ _ \/ __| __| / /| |_) | |_ | |     __) | | | | || ||___ \ 
//   | |  __/\__ \ |_ / / |  _ <|  _|| |___ / __/| |_| |__   _|__) |
//   |_|\___||___/\__/_/  |_| \_\_|   \____|_____|\___/   |_||____/ 
package rfc2045
import "testing"

// % go test -tags=fuzz -fuzz=FuzzParameter -fuzztime=1m ./rfc2045
func FuzzParameter(f *testing.F) {
	ctypeseeds := []string{
		"message/delivery-status; charset=UFT-8;",
		`message/delivery-status; name="deliverystatus.txt"`,
		`message/delivery-status; name="dsn_status"`,
		`message/feedback-report`,
		`message/rfc822; name="959479146"`,
		`multipart/alternative; boundary="0000000000002895b3056cdb87ea"`,
		`multipart/alternative; boundary="_----------=_1634301717326132"`,
		`multipart/mixed; boundary="---E/mjVtpDQzYXz0cXDNcneko202"`,
		`multipart/mixed; boundary="===============2022000000220202022=="`,
		`multipart/mixed; boundary="Apple-Mail=_9FA97D51-44FA-47B6-A4B2-34BBD227EAE2"`,
		`multipart/related; boundary="2ee2740843881dd7b2030f2301a1799d"`,
		`multipart/report; boundary="000000000000288e03056cdb87e8"; report-type=delivery-status`,
		`text/html; charset="ISO-8859-1"`,
		`text/html; charset=3D&quot;utf-8&quot;`,
		`text/plain; charset=unicode-1-1-utf-7`,
		`text/rfc822-headers; Content-Transfer-Encoding: 8bit`,
	}
	for _, e := range ctypeseeds { f.Add(e + "\n") }
	f.Fuzz(func(t *testing.T, seed string) { _ = Parameter(seed, "boundary") })
}

