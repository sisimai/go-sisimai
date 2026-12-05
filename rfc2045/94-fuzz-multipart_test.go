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

// % go test -tags=fuzz -fuzz=FuzzMakeFlat -fuzztime=1m ./rfc2045
func FuzzMakeFlat(f *testing.F) {
	ctypevalue := ` multipart/report; report-type=delivery-status; boundary="EEE00000.0000000011/NEKO.EXAMPLE.ORG"`
	multiparts := `--EEE00000.0000000011/NEKO.EXAMPLE.ORG

The original message was received at Thu, 9 Apr 1995 23:34:45 -0800
from sironeko@example.org

    ----- The following addresses had delivery problems -----
<kijitora@nyaan.example.com>  (unrecoverable error)

----- Transcript of session follows -----
<kijitora@nyaan.example.com>... Deferred: Connection timed out
            with nyaan.example.com.
Message could not be delivered for 5 days
Message will be deleted from queue

--EEE00000.0000000011/NEKO.EXAMPLE.ORG
content-type: message/delivery-status

Reporting-MTA: dns; neko.example.org

Original-Recipient: rfc822;kijitora@nyaan.example.com
Final-Recipient: rfc822;kijitora@nyaan.example.com
Action: failed
Status: 4.0.0
Diagnostic-Code: smtp; 426 connection timed out
Last-Attempt-Date: Thu, 29 Apr 1995 23:34:45 -0800

--EEE00000.0000000011/NEKO.EXAMPLE.ORG
content-type: message/rfc822

[original message goes here]

--EEE00000.0000000011/NEKO.EXAMPLE.ORG--
`
	f.Add(multiparts)
	f.Fuzz(func(t *testing.T, part string) { _, _ = MakeFlat(ctypevalue, &multiparts) })
}

