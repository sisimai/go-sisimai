//go:build fuzz

// Copyright (C) 2026 azumakuniyuki and sisimai development team, All rights reserved.
// This software is distributed under The BSD 2-Clause License.
package rfc3464

//  _____         _      ______  _____ ____ _____ _  _    __   _  _   
// |_   _|__  ___| |_   / /  _ \|  ___/ ___|___ /| || |  / /_ | || |  
//   | |/ _ \/ __| __| / /| |_) | |_ | |     |_ \| || |_| '_ \| || |_ 
//   | |  __/\__ \ |_ / / |  _ <|  _|| |___ ___) |__   _| (_) |__   _|
//   |_|\___||___/\__/_/  |_| \_\_|   \____|____/   |_|  \___/   |_|  
import "testing"

// % go test -tags=fuzz -fuzz=FuzzReturnedBy -fuzztime=1m ./rfc3464
func FuzzReturnedBy(f *testing.F) {
	xfieldlist := []string{
		"X-Yandex-Forward: 10104c00ad0726da5f37374723b1e0c8",
		"X-Yandex-Front: mxback1h.mail.yandex.net",
		"X-Yandex-Queue-ID: 367D79E130D",
		"X-Yandex-Uniq: 92309766-f1c8-4bd4-92bc-657c75766587",
		"X-ZohoMail: Si CHF_MF_NL SS_10 UW48 UB48 FMWL UW48 UB48 SGR3_1_09124_42",
		"X-PowerMTA-BounceCategory: bad-mailbox",
		"X-PowerMTA-VirtualMTA: mail22.neko.example.net",
		"X-AOL-IP: 192.237.151.15",
		"X-AOL-SCOLL-EIL: 1",
		"X-AOL-VSS-INFO: 5600.1067/98281",
	}
	for _, e := range xfieldlist { f.Add(e) }
	f.Fuzz(func(t *testing.T, text string) { _ = returnedby(text) })
}

