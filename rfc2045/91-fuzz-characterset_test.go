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

// % go test -tags=fuzz -fuzz=FuzzCharacterSet -fuzztime=1m ./rfc2045
func FuzzCharacterSet(f *testing.F) {
	encodedset := []string{
		"=?us-ascii?Q?+dXhSLkQ6xxGC6dfozEJ2Dryoxz+NH5hzSsRe/O4IKkpjyfd1cV9rUlABmVq?=",
		"=?utf-8?B?44OL44Oj44O844Oz?=",
		"=?ISO-2022-JP?B?GyRCJWYhPCU2ITwbKEI=?= Neko (kijitora@example.co.jp)",
		"=?utf-8?B?44GC44Go57ie5LiJ5q+b54yr44Gr6ZuJ55m954yr44Gu6Kaq5a2Q?=",
		"SMTP; 550 5.1.1 <=?utf-8?B?8J+QiPCfkIg=?=@example.org>... User unknown",
		"=?UTF-8?Q?Votre_deuxi=C3=A8me_paire_de_chaussures_=C3=A0_5_euros?=",
		"?iso-8859-15?Q?shironeko?= <shironeko@nyaan.example.awsapps.com>",
	}
	for _, e := range encodedset { f.Add(e + "\n") }
	f.Fuzz(func(t *testing.T, seed string) { _ = CharacterSet(seed) })
}

