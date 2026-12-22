// Copyright (C) 2025 azumakuniyuki and sisimai development team, All rights reserved.
// This software is distributed under The BSD 2-Clause License.
package lhost

//  _____         _      ___ _               _   
// |_   _|__  ___| |_   / / | |__   ___  ___| |_ 
//   | |/ _ \/ __| __| / /| | '_ \ / _ \/ __| __|
//   | |  __/\__ \ |_ / / | | | | | (_) \__ \ |_ 
//   |_|\___||___/\__/_/  |_|_| |_|\___/|___/\__|
import "testing"
import "os"
import "io"
import "strings"
import "net/mail"
import "path/filepath"
import "libsisimai.org/sisimai/v5/siba"
import "libsisimai.org/sisimai/v5/rfc5322"

func TestInquire34(t *testing.T) {
	en := "IMailServer"
	fn := "lhost.InquireFor[" + en + "]"
	ae := []string{
		"lhost-imailserver-01", "lhost-imailserver-02", "lhost-imailserver-03", "lhost-imailserver-04",
		"lhost-imailserver-06", 
	}
	cv := InquireFor[en](nil) 
	cx := 0
	cx++; if cv != nil { t.Errorf("%s(nil) did not return nil", fn) }

	for _, e := range ae {
		ef    := filepath.Join("..", "set-of-emails", "maildir", "bsd", e); ef += ".eml"
		eb, _ := os.ReadFile(ef); ee := string(eb)
		eo, _ := mail.ReadMessage(strings.NewReader(ee))
		bo, _ := io.ReadAll(eo.Body)
		bf    := &siba.BeforeFact{
			Headers: rfc5322.Headers(&eo.Header),
			Payload: string(bo),
		}

		cv = InquireFor[en](bf)
		cx++; if cv == nil                    { t.Fatalf("%s(%s) returns nil", fn, e) }
		cx++; if len(cv.Digest) < 1           { t.Errorf("%s(%s).Digest is empty", fn, e) }
		cx++; if cv.Digest[0].Agent     != "" { t.Errorf("%s(%s).Digest.Agent is not empty", fn, e) }
		cx++; if cv.Digest[0].Recipient == "" { t.Errorf("%s(%s).Digest.Recipient is empty", fn, e) }
		cx++; if cv.RFC822 == ""              { t.Errorf("%s(%s).RFC822 is empty (%d)", fn, e, len(cv.RFC822)) }
	}

	// A bounce message without "Subject:" and "To:" headers, and an original
	// message without "From:" and "To:" headers, must not panic with
	// "slice bounds out of range [0] with length 0" (see #567).
	bf := &siba.BeforeFact{
		Headers: map[string][]string{"x-mailer": []string{"<SMTP32 v8.22>"}},
		Payload: "Unknown user: kijitora@example.com\n\nOriginal message follows.\n\nSubject: Nyaaan\n\nNyaan\n",
	}
	cv = InquireFor[en](bf)
	cx++; if cv == nil                    { t.Fatalf("%s(no subject/to headers) returns nil", fn) }
	cx++; if len(cv.Digest) < 1           { t.Errorf("%s(no subject/to headers).Digest is empty", fn) }
	cx++; if cv.Digest[0].Recipient == "" { t.Errorf("%s(no subject/to headers).Digest.Recipient is empty", fn) }
	cx++; if cv.RFC822 == ""              { t.Errorf("%s(no subject/to headers).RFC822 is empty", fn) }

	t.Logf("The number of tests = %d", cx)
}

