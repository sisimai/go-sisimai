// Copyright (C) 2025 azumakuniyuki and sisimai development team, All rights reserved.
// This software is distributed under The BSD 2-Clause License.
package lhost

//  _____         _      ___ _               _   
// |_   _|__  ___| |_   / / | |__   ___  ___| |_ 
//   | |/ _ \/ __| __| / /| | '_ \ / _ \/ __| __|
//   | |  __/\__ \ |_ / / | | | | | (_) \__ \ |_ 
//   |_|\___||___/\__/_/  |_|_| |_|\___/|___/\__|
import "testing"
import "libsisimai.org/sisimai/v5/eb"
import "os"
import "io"
import "strings"
import "net/mail"
import "path/filepath"
import "libsisimai.org/sisimai/v5/siba"
import "libsisimai.org/sisimai/v5/rfc5322"

func TestInquire12(t *testing.T) {
	en := "AmazonSES"
	fn := "lhost.InquireFor[" + en + "]"
	ae := []string{
		"lhost-amazonses-10", "lhost-amazonses-11", "lhost-amazonses-12", "lhost-amazonses-13",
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

	t.Logf("The number of tests = %d", cx)
}

func TestAmazonSESAutoReplyRecipients(t *testing.T) {
	const payload = `{"notificationType":"Bounce","bounce":{"bounceType":"Transient","bounceSubType":"AutoReply",
"bouncedRecipients":[{"emailAddress":"one@example.org"},{"emailAddress":"two@example.org"}]}}`
	for _, e := range []struct {
		body string
		away bool
	}{
		{payload, true},
		{strings.Replace(payload, "Transient", "Permanent", 1), false},
		{strings.Replace(payload, "AutoReply", "General", 1), false},
	} {
		bf := &siba.BeforeFact{
			Headers: map[string][]string{"subject": {"AWS Notification Message"}},
			Payload: e.body,
		}
		got := InquireFor["AmazonSES"](bf)
		if got == nil || len(got.Digest) != 2 { t.Fatalf("Expected two recipients, got %+v", got) }
		for _, d := range got.Digest {
			if (d.Reason == eb.ReAWAY) != e.away { t.Errorf("Unexpected reason %q for %s", d.Reason, e.body) }
		}
	}
}
