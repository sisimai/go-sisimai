//go:build fuzz

// Copyright (C) 2026 azumakuniyuki and sisimai development team, All rights reserved.
// This software is distributed under The BSD 2-Clause License.
package message

//  _____         _      __                                        
// |_   _|__  ___| |_   / / __ ___   ___  ___ ___  __ _  __ _  ___ 
//   | |/ _ \/ __| __| / / '_ ` _ \ / _ \/ __/ __|/ _` |/ _` |/ _ \
//   | |  __/\__ \ |_ / /| | | | | |  __/\__ \__ \ (_| | (_| |  __/
//   |_|\___||___/\__/_/ |_| |_| |_|\___||___/___/\__,_|\__, |\___|
//                                                      |___/      
import "testing"
import "os"
import "strings"
import "strconv"
import "path/filepath"
import "libsisimai.org/sisimai/v5/lhost"

func callLhostInquire(f *testing.F, v string) {
	emailfile0 := filepath.Join("..", "set-of-emails", "maildir", "bsd", "lhost-" + strings.ToLower(v) + "-0")
	for j := 1; j < 5; j++ {
		payload, nyaan := os.ReadFile(emailfile0 + strconv.Itoa(j) + ".eml")
		if nyaan != nil || len(payload) < 1 { continue }
		f.Add(string(payload))
	}
	f.Fuzz(func(t *testing.T, data string) {
		mesg := Rise(&data, nil); if mesg == nil || mesg.IsEmpty() == true { return }
		_ = lhost.InquireFor[v](mesg)
	})
}

// % go test -tags=fuzz -fuzz=FuzzSiftSendmail -fuzztime=1m ./message
func FuzzSiftActivehunter(f *testing.F) { callLhostInquire(f, "Activehunter") }
func FuzzSiftAmazonSES(f *testing.F) { callLhostInquire(f, "AmazonSES") }
func FuzzSiftApacheJames(f *testing.F) { callLhostInquire(f, "ApacheJames") }
func FuzzSiftBiglobe(f *testing.F) { callLhostInquire(f, "Biglobe") }
func FuzzSiftCourier(f *testing.F) { callLhostInquire(f, "Courier") }
func FuzzSiftDeutscheTelekom(f *testing.F) { callLhostInquire(f, "DeutscheTelekom") }
func FuzzSiftDomino(f *testing.F) { callLhostInquire(f, "Domino") }
func FuzzSiftDragonFly(f *testing.F) { callLhostInquire(f, "DragonFly") }
func FuzzSiftEinsUndEins(f *testing.F) { callLhostInquire(f, "EinsUndEins") }
func FuzzSiftExchange2003(f *testing.F) { callLhostInquire(f, "Exchange2003") }
func FuzzSiftExchange2007(f *testing.F) { callLhostInquire(f, "Exchange2007") }
func FuzzSiftExim(f *testing.F) { callLhostInquire(f, "Exim") }
func FuzzSiftEZweb(f *testing.F) { callLhostInquire(f, "EZweb") }
func FuzzSiftFML(f *testing.F) { callLhostInquire(f, "FML") }
func FuzzSiftGmail(f *testing.F) { callLhostInquire(f, "Gmail") }
func FuzzSiftGMX(f *testing.F) { callLhostInquire(f, "GMX") }
func FuzzSiftGoogleGroups(f *testing.F) { callLhostInquire(f, "GoogleGroups") }
func FuzzSiftGoogleWorkspace(f *testing.F) { callLhostInquire(f, "GoogleWorkspace") }
func FuzzSiftIMailServer(f *testing.F) { callLhostInquire(f, "IMailServer") }
func FuzzSiftKDDI(f *testing.F) { callLhostInquire(f, "KDDI") }
func FuzzSiftMailFoundry(f *testing.F) { callLhostInquire(f, "MailFoundry") }
func FuzzSiftMailMarshal(f *testing.F) { callLhostInquire(f, "MailMarshal") }
func FuzzSiftMessagingServer(f *testing.F) { callLhostInquire(f, "MessagingServer") }
func FuzzSiftmFILTER(f *testing.F) { callLhostInquire(f, "mFILTER") }
func FuzzSiftMimecast(f *testing.F) { callLhostInquire(f, "Mimecast") }
func FuzzSiftNotes(f *testing.F) { callLhostInquire(f, "Notes") }
func FuzzSiftOpenSMTPD(f *testing.F) { callLhostInquire(f, "OpenSMTPD") }
func FuzzSiftPostfix(f *testing.F) { callLhostInquire(f, "Postfix") }
func FuzzSiftqmail(f *testing.F) { callLhostInquire(f, "qmail") }
func FuzzSiftSendmail(f *testing.F) { callLhostInquire(f, "Sendmail") }
func FuzzSiftTrendMicro(f *testing.F) { callLhostInquire(f, "TrendMicro") }
func FuzzSiftV5sendmail(f *testing.F) { callLhostInquire(f, "V5sendmail") }
func FuzzSiftVerizon(f *testing.F) { callLhostInquire(f, "Verizon") }
func FuzzSiftX1(f *testing.F) { callLhostInquire(f, "X1") }
func FuzzSiftX2(f *testing.F) { callLhostInquire(f, "X2") }
func FuzzSiftX3(f *testing.F) { callLhostInquire(f, "X3") }
func FuzzSiftX6(f *testing.F) { callLhostInquire(f, "X6") }
func FuzzSiftZoho(f *testing.F) { callLhostInquire(f, "Zoho") }
