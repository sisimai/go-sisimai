//go:build fuzz

//  _____         _      __                              
// |_   _|__  ___| |_   / / __ ___  __ _ ___  ___  _ __  
//   | |/ _ \/ __| __| / / '__/ _ \/ _` / __|/ _ \| '_ \ 
//   | |  __/\__ \ |_ / /| | |  __/ (_| \__ \ (_) | | | |
//   |_|\___||___/\__/_/ |_|  \___|\__,_|___/\___/|_| |_|
package reason
import "testing"
import "libsisimai.org/sisimai/v5/siba"

// % go test -tags=fuzz -fuzz=FuzzFind -fuzztime=1m ./reason
func FuzzFind(f *testing.F) {
	var PseudoFact = []struct{
		diagnostic string;
		statuscode string;
		esmtpcodes string;
		commandset string;
		reasonname string;
		hardbounce   bool;
	}{
		{"550 5.1.1 <neko@example.jp>... User Unknown", "5.1.1", "550", "RCPT", "UserUnknown", true},
		{"450 4.2.2 <cat@example.org>... Mailbox Full", "4.2.2", "450", "DATA", "MailboxFull", false},
		{"554 5.7.1 Service unavailable; client [192.0.2.1] blocked using Spamhaus", "5.7.1", "554", "MAIL", "Blocked", false},
		{"550 5.7.26 This mail has been blocked because the sender is unauthenticated.", "5.7.26", "550", "DATA", "AuthFailure", false},
		{"400 4.0.0 Unknown error", "4.7.0", "421", "DATA", "Undefined", false},
	}
	for _, e := range PseudoFact {
		f.Add(e.diagnostic, e.statuscode, e.esmtpcodes, e.commandset, e.reasonname, e.hardbounce)
	}
	f.Fuzz(func(t *testing.T, diag, stat, code, comm, name string, hard bool) {
		fo := &siba.Fact{
			DiagnosticCode: diag,
			DeliveryStatus: stat,
			ReplyCode:      code,
			Command:        comm,
			Reason:         name,
			HardBounce:     hard,
		}
		_ = Find(fo)
	})
}

