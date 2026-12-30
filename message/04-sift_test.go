// Copyright (C) 2025 azumakuniyuki and sisimai development team, All rights reserved.
// This software is distributed under The BSD 2-Clause License.
package message

//  _____         _      __                                        
// |_   _|__  ___| |_   / / __ ___   ___  ___ ___  __ _  __ _  ___ 
//   | |/ _ \/ __| __| / / '_ ` _ \ / _ \/ __/ __|/ _` |/ _` |/ _ \
//   | |  __/\__ \ |_ / /| | | | | |  __/\__ \__ \ (_| | (_| |  __/
//   |_|\___||___/\__/_/ |_| |_| |_|\___||___/___/\__,_|\__, |\___|
//                                                      |___/      
import "testing"
import "strings"
import "io"
import "os"
import "net/mail"
import "libsisimai.org/sisimai/v5/eb"
import "libsisimai.org/sisimai/v5/siba"
import "libsisimai.org/sisimai/v5/rfc5322"

func TestSift(t *testing.T) {
	fn := "message.sift"
	fs := "siba.BeforeFact"
	ae := "../set-of-emails/maildir/bsd/lhost-postfix-55.eml"
	cx := 0
	bf := new(siba.BeforeFact)
	bx, _ := os.ReadFile(ae); cx++; if len(bx) == 0 {
		t.Fatalf("os.ReadFile(%s) returns an empty string", ae)
	}
	et := string(bx); em, _ := mail.ReadMessage(strings.NewReader(et))
	by, _ := io.ReadAll(em.Body); cx++; if len(by) == 0 {
		t.Fatalf("io.ReadAll(%s) returns an empty string", ae)
	}

	bf.Sender  = "MAILER-DAEMON Fri Feb  2 18:30:22 2018"
	bf.Headers = rfc5322.Headers(&em.Header)
	bf.Payload = string(by)

	cx++; if len(bf.Headers) == 0             { t.Errorf("rfc5322.Headers() returns empty headers") }
	cx++; if cv := sift(nil, nil); cv == true { t.Errorf("%s(nil) returns true", fn) }
	cx++; if cv := sift(bf, nil); cv == false { t.Errorf("%s(bf) returns false", fn) }
	cx++; if len(bf.Digest)  == 0             { t.Errorf("bf.Digest is empty") }

	dx := bf.Digest[0]
	cx++; if dx.Action       != eb.AeFAIL     { t.Errorf("%s.Digest.Action is not `failed`: %s", fs, dx.Action) }
	cx++; if dx.Agent        != "Postfix"     { t.Errorf("%s.Digest.Agent is not `Postfix`: %s", fs, dx.Agent) }
	cx++; if dx.Alias        == ""            { t.Errorf("%s.Digest.Alias is empty", fs) }
	cx++; if dx.Command      != eb.CeRCPT     { t.Errorf("%s.Digest.Command is not `RCPT`: %s", fs, dx.Command) }
	cx++; if dx.FeedbackType != ""            { t.Errorf("%s.Digest.FeedbackType is not empty: %s", fs, dx.FeedbackType) }
	cx++; if dx.Date         == ""            { t.Errorf("%s.Digest.Date is empty", fs) }
	cx++; if dx.Diagnosis    == ""            { t.Errorf("%s.Digest.Diagnosis is empty", fs) }
	cx++; if dx.Lhost        == ""            { t.Errorf("%s.Digest.Lhost is empty", fs) }
	cx++; if dx.Reason       != ""            { t.Errorf("%s.Digest.Reason is not empty: %s", fs, dx.Reason) }
	cx++; if dx.Recipient    == ""            { t.Errorf("%s.Digest.Recipient is empty", fs) }
	cx++; if dx.ReplyCode    != "552"         { t.Errorf("%s.Digest.ReplyCode is not `552`: %s", fs, dx.ReplyCode) }
	cx++; if dx.Rhost        == ""            { t.Errorf("%s.Digest.Rhost is empty", fs) }
	cx++; if dx.Spec         != "SMTP"        { t.Errorf("%s.Digest.Spec is not `SMTP`: %s", fs, dx.Spec) }
	cx++; if dx.Status       != "5.0.0"       { t.Errorf("%s.Digest.Status is not `5.0.0`: %s", fs, dx.Status) }

	t.Logf("The number of tests = %d", cx)
}

func TestRiseSubjectCase(t *testing.T) {
	raw, err := os.ReadFile("../set-of-emails/maildir/bsd/lhost-postfix-55.eml")
	if err != nil { t.Fatal(err) }

	const subject = "Undelivered Mail Returned to Sender"
	for input, want := range map[string]string{
		"Undelivered Mail: Grüße 日本語": "Undelivered Mail: Grüße 日本語",
		"fW: Undelivered Mail ÜBER":    "undelivered mail über",
		"FwD: Undelivered Mail ÉTÉ":    "undelivered mail été",
	} {
		email := strings.Replace(string(raw), "Subject: " + subject, "Subject: " + input, 1)
		got := ""
		Rise(&email, func(arg *siba.CallbackArg0) (map[string]interface{}, error) {
			got = arg.Headers["subject"][0]
			return nil, nil
		})
		if got != want {
			t.Errorf("Subject %q became %q, want %q", input, got, want)
		}
	}
}
