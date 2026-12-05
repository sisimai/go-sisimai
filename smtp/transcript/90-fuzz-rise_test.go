//go:build fuzz

// Copyright (C) 2026 azumakuniyuki and sisimai development team, All rights reserved.
// This software is distributed under The BSD 2-Clause License.
//  _____         _      __             _           ___                                 _       _   
// |_   _|__  ___| |_   / /__ _ __ ___ | |_ _ __   / / |_ _ __ __ _ _ __  ___  ___ _ __(_)_ __ | |_ 
//   | |/ _ \/ __| __| / / __| '_ ` _ \| __| '_ \ / /| __| '__/ _` | '_ \/ __|/ __| '__| | '_ \| __|
//   | |  __/\__ \ |_ / /\__ \ | | | | | |_| |_) / / | |_| | | (_| | | | \__ \ (__| |  | | |_) | |_ 
//   |_|\___||___/\__/_/ |___/_| |_| |_|\__| .__/_/   \__|_|  \__,_|_| |_|___/\___|_|  |_| .__/ \__|
//                                         |_|                                           |_|        
package transcript
import "testing"

// % go test -tags=fuzz -fuzz=FuzzRise -fuzztime=1m ./smtp/transcript
func FuzzRise(f *testing.F) {
	transcript := `
Out: 220 mx22.example.com ESMTP MAIL SYSTEM
In:  EHLO mx22.example.com
Out: 250-mx22.example.com
Out: 250-PIPELINING
Out: 250-SIZE 33554432
Out: 250-ETRN
Out: 250-STARTTLS
Out: 250-AUTH PLAIN LOGIN DIGEST-MD5 CRAM-MD5
Out: 250-AUTH=PLAIN LOGIN DIGEST-MD5 CRAM-MD5
Out: 250-XFORWARD NAME ADDR PROTO HELO SOURCE PORT IDENT
Out: 250-ENHANCEDSTATUSCODES
Out: 250-8BITMIME
Out: 250-DSN
Out: 250 CHUNKING
In:  XFORWARD NAME=neko2.y.example.co.jp ADDR=230.0.113.2
    PORT=53672
Out: 250 2.0.0 Ok
In:  XFORWARD PROTO=SMTP HELO=neko2.y.example.co.jp
    IDENT=2LYC6642BLzFK3MM SOURCE=REMOTE
Out: 250 2.0.0 Ok
In:  MAIL
    FROM:<CP85l3ba044547=libsisimai.net@err.y.example.co.jp>
    SIZE=20088
Out: 250 2.1.0 Ok
In:  RCPT TO:<kijitora@libsisimai.net> ORCPT=rfc822;kijitora@libsisimai.net
Out: 250 2.1.5 Ok
In:  DATA
Out: 354 End data with <CR><LF>.<CR><LF>
Out: 451 4.3.0 Error: queue file write error
In:  QUIT
Out: 221 2.0.0 Bye
`
	f.Add(transcript)
	f.Fuzz(func(t *testing.T, tran string) { _ = Rise(tran, "Out:", "In:") })
}

