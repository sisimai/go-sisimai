// Copyright (C) 2025-2026 azumakuniyuki and sisimai development team, All rights reserved.
// This software is distributed under The BSD 2-Clause License.
package reason

//  _____         _      __                              
// |_   _|__  ___| |_   / / __ ___  __ _ ___  ___  _ __  
//   | |/ _ \/ __| __| / / '__/ _ \/ _` / __|/ _ \| '_ \ 
//   | |  __/\__ \ |_ / /| | |  __/ (_| \__ \ (_) | | | |
//   |_|\___||___/\__/_/ |_|  \___|\__,_|___/\___/|_| |_|
import "testing"
import "libsisimai.org/sisimai/v5/eb"
import "libsisimai.org/sisimai/v5/siba"

func TestFind(t *testing.T) {
	fn := "reason.Find"
	cx := 0
	cw := []siba.Fact{
		siba.Fact{},
		siba.Fact{Reason: eb.Re___0},

		// Delivered
		siba.Fact{DeliveryStatus: "2.2.2", ReplyCode: "250"},

		// Blocked
		siba.Fact{DiagnosticCode: "", Action: eb.CeEHLO},
		siba.Fact{DiagnosticCode: "", Action: eb.CeHELO},

		// MailboxFull
		siba.Fact{DiagnosticType: "SMTP", Reason: eb.ReFULL},
		siba.Fact{DiagnosticType: "SMTP", DeliveryStatus: "4.2.2"},
		siba.Fact{DiagnosticType: "SMTP", DiagnosticCode: "Full Mailbox"},

		// EmailTooLarge
		siba.Fact{DiagnosticType: "SMTP", DeliveryStatus: "5.2.3"},
		siba.Fact{DiagnosticType: "SMTP", DiagnosticCode: "Message too big"},
		siba.Fact{DiagnosticType: "SMTP", DeliveryStatus: "5.3.4"},
		siba.Fact{DiagnosticType: "SMTP", DiagnosticCode: "Message too large"},

		// MailerError
		siba.Fact{DiagnosticType: "X-UNIX", DeliveryStatus: "5.0.0"},
		siba.Fact{DiagnosticType: "X-UNIX", DiagnosticCode: "X-Unix: 127;"},

		// SystemError
		siba.Fact{DiagnosticType: "X-UNIX", Reason: eb.Re___1},
		siba.Fact{DiagnosticType: "", DiagnosticCode: "local configuration error"},

		// Expired
		siba.Fact{Reason: eb.ReTIME},
		siba.Fact{DiagnosticCode: "Message timed out"},

		// NetworkError
		siba.Fact{Reason: eb.ReINET},
		siba.Fact{DiagnosticCode: "No route to host"},

		// UserUnknown, Filtered
		siba.Fact{Reason: eb.ReUSER, DiagnosticCode: "User unknown", DeliveryStatus: "5.1.1"},
		siba.Fact{Reason: eb.ReUSER, DiagnosticCode: "User unknown", DeliveryStatus: "5.1.2"},

		// HostUnknown
		siba.Fact{Reason: eb.ReHOST, DiagnosticCode: "Unknown Host", DeliveryStatus: "5.1.0"},

		// FailedSTARTTLS
		siba.Fact{Reason: eb.Re___1, Command: eb.CeTTLS},
		siba.Fact{ReplyCode: "523"},
		siba.Fact{DiagnosticCode: "STARTTLS is required to send mail"},

		// ContentError
		siba.Fact{DiagnosticType: "NEKO", Reason: eb.Re___0},
		siba.Fact{DiagnosticType: "NEKO", Reason: eb.Re___0, DeliveryStatus: "4.6.0"},
		siba.Fact{DiagnosticType: "NEKO", Reason: eb.Re___0, DeliveryStatus: "5.6.0"},

		// SecurityError
		siba.Fact{Reason: eb.ReSAFE, DeliveryStatus: "4.7.0"},
		siba.Fact{Reason: eb.ReSAFE, DeliveryStatus: "5.7.0"},
		siba.Fact{DiagnosticCode: "Verification failure"},

		// SyntaxError
		siba.Fact{DiagnosticType: "NEKO", Reason: eb.Re___0, ReplyCode: "503"},

		// Undefined
		siba.Fact{DiagnosticType: "NEKO", Reason: eb.Re___0},
		siba.Fact{DiagnosticType: "NEKO", DeliveryStatus: "5.0.900"},
		siba.Fact{DiagnosticType: "NEKO", DiagnosticCode: ""},
		siba.Fact{DiagnosticType: "NEKO", DiagnosticCode: "", Action: eb.AeSTAY},
		siba.Fact{DiagnosticType: "NEKO", DiagnosticCode: "", Action: eb.AeFAIL},

		// OnHold
		siba.Fact{DiagnosticType: "NEKO", Reason: eb.Re___1},
		siba.Fact{DiagnosticType: "NEKO", DeliveryStatus: "5.0.901"},
		siba.Fact{DiagnosticType: "NEKO", Action: eb.AeSTAY},
		siba.Fact{DiagnosticCode: "Nyaaaaaan?"},

		// Vacation
		siba.Fact{DiagnosticType: "SMTP", Reason: eb.ReAWAY},
		siba.Fact{DiagnosticType: "SMTP", DiagnosticCode: "I am out of the office today"},
	}

	for j, e := range cw {
		cx++; if cr := Find(&e); cr == "" { t.Errorf("%s(%d) returns %s", fn, j, cr) }
	}
	cx++; if cr := Find(nil); cr != "" { t.Errorf("%s(nil) returns %s", fn, cr) }

	t.Logf("The number of tests = %d", cx)
}

func TestAnotherOne(t *testing.T) {
	fn := "reason.anotherone"
	cx := 0
	cv := anotherone(nil)

	cx++; if cv != "" { t.Errorf("%s(nil) returns %s", fn, cv) }
	t.Logf("The number of tests = %d", cx)
}

func TestDiagnosticProbeConditions(t *testing.T) {
	for _, e := range []struct {
		probe, command, status, diagnostic string
		want bool
	}{
		{eb.ReFILT, eb.CeRCPT, "5.1.1", "User Unknown", false},
		{eb.ReFILT, eb.CeDATA, "5.1.1", "User Unknown", true},
		{eb.ReFILT, eb.CeRCPT, "5.2.1", "User Unknown", true},
		{eb.ReUSER, eb.CeDATA, "5.7.1", "User Unknown", false},
		{eb.ReUSER, eb.CeRCPT, "5.7.1", "User Unknown", true},
		{eb.ReUSER, eb.CeDATA, "5.1.1", "User Unknown", true},
		{eb.ReFROM, eb.CeRCPT, "5.1.1", "Échec: Administrative Prohibition", false},
		{eb.ReFROM, eb.CeMAIL, "5.1.1", "Échec: Administrative Prohibition", true},
		{eb.ReFROM, eb.CeDATA, "5.2.2", "Échec: Administrative Prohibition", true},
		{eb.ReFROM, eb.CeRCPT, "", "Échec: Administrative Prohibition", true},
	} {
		fo := &siba.Fact{Command: e.command, DeliveryStatus: e.status, DiagnosticCode: e.diagnostic}
		if got := ProbesInto[e.probe](fo); got != e.want {
			t.Errorf("%s(%s, %s, %q) = %v, want %v", e.probe, e.command, e.status, e.diagnostic, got, e.want)
		}
	}
}

func BenchmarkDiagnosticProbeSkip(b *testing.B) {
	for _, e := range []struct{ probe, command, status string }{
		{eb.ReFILT, eb.CeRCPT, "5.1.1"},
		{eb.ReUSER, eb.CeDATA, "5.7.1"},
		{eb.ReFROM, eb.CeRCPT, "5.1.1"},
	} {
		b.Run(e.probe, func(b *testing.B) {
			fo := &siba.Fact{Command: e.command, DeliveryStatus: e.status, DiagnosticCode: "Recipient Address Rejected: User Unknown"}
			b.ReportAllocs()
			for b.Loop() { ProbesInto[e.probe](fo) }
		})
	}
}
