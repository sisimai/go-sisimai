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

// % go test -tags=fuzz -fuzz=FuzzSiftActivehunter -fuzztime=1m ./message
func FuzzSiftActivehunter(f *testing.F) { callLhostInquire(f, "Activehunter") }

// % go test -tags=fuzz -fuzz=FuzzSiftAmazonSES -fuzztime=1m ./message
func FuzzSiftAmazonSES(f *testing.F) { callLhostInquire(f, "AmazonSES") }

// % go test -tags=fuzz -fuzz=FuzzSiftApacheJames -fuzztime=1m ./message
func FuzzSiftApacheJames(f *testing.F) { callLhostInquire(f, "ApacheJames") }

// % go test -tags=fuzz -fuzz=FuzzSiftBiglobe -fuzztime=1m ./message
func FuzzSiftBiglobe(f *testing.F) { callLhostInquire(f, "Biglobe") }

// % go test -tags=fuzz -fuzz=FuzzSiftCourier -fuzztime=1m ./message
func FuzzSiftCourier(f *testing.F) { callLhostInquire(f, "Courier") }

// % go test -tags=fuzz -fuzz=FuzzSiftDeutscheTelekom -fuzztime=1m ./message
func FuzzSiftDeutscheTelekom(f *testing.F) { callLhostInquire(f, "DeutscheTelekom") }

// % go test -tags=fuzz -fuzz=FuzzSiftDomino -fuzztime=1m ./message
func FuzzSiftDomino(f *testing.F) { callLhostInquire(f, "Domino") }

// % go test -tags=fuzz -fuzz=FuzzSiftDragonFly -fuzztime=1m ./message
func FuzzSiftDragonFly(f *testing.F) { callLhostInquire(f, "DragonFly") }

// % go test -tags=fuzz -fuzz=FuzzSiftEinsUndEins -fuzztime=1m ./message
func FuzzSiftEinsUndEins(f *testing.F) { callLhostInquire(f, "EinsUndEins") }

// % go test -tags=fuzz -fuzz=FuzzSiftExchange2003 -fuzztime=1m ./message
func FuzzSiftExchange2003(f *testing.F) { callLhostInquire(f, "Exchange2003") }

// % go test -tags=fuzz -fuzz=FuzzSiftExchange2007 -fuzztime=1m ./message
func FuzzSiftExchange2007(f *testing.F) { callLhostInquire(f, "Exchange2007") }

// % go test -tags=fuzz -fuzz=FuzzSiftExim -fuzztime=1m ./message
func FuzzSiftExim(f *testing.F) { callLhostInquire(f, "Exim") }

// % go test -tags=fuzz -fuzz=FuzzSiftEZweb -fuzztime=1m ./message
func FuzzSiftEZweb(f *testing.F) { callLhostInquire(f, "EZweb") }

// % go test -tags=fuzz -fuzz=FuzzSiftFML -fuzztime=1m ./message
func FuzzSiftFML(f *testing.F) { callLhostInquire(f, "FML") }

// % go test -tags=fuzz -fuzz=FuzzSiftGmail -fuzztime=1m ./message
func FuzzSiftGmail(f *testing.F) { callLhostInquire(f, "Gmail") }

// % go test -tags=fuzz -fuzz=FuzzSiftGMX -fuzztime=1m ./message
func FuzzSiftGMX(f *testing.F) { callLhostInquire(f, "GMX") }

// % go test -tags=fuzz -fuzz=FuzzSiftGoogleGroups -fuzztime=1m ./message
func FuzzSiftGoogleGroups(f *testing.F) { callLhostInquire(f, "GoogleGroups") }

// % go test -tags=fuzz -fuzz=FuzzSiftGoogleWorkspace -fuzztime=1m ./message
func FuzzSiftGoogleWorkspace(f *testing.F) { callLhostInquire(f, "GoogleWorkspace") }

// % go test -tags=fuzz -fuzz=FuzzSiftIMailServer -fuzztime=1m ./message
func FuzzSiftIMailServer(f *testing.F) { callLhostInquire(f, "IMailServer") }

// % go test -tags=fuzz -fuzz=FuzzSiftKDDI -fuzztime=1m ./message
func FuzzSiftKDDI(f *testing.F) { callLhostInquire(f, "KDDI") }

// % go test -tags=fuzz -fuzz=FuzzSiftMailFoundry -fuzztime=1m ./message
func FuzzSiftMailFoundry(f *testing.F) { callLhostInquire(f, "MailFoundry") }

// % go test -tags=fuzz -fuzz=FuzzSiftMailMarshal -fuzztime=1m ./message
func FuzzSiftMailMarshal(f *testing.F) { callLhostInquire(f, "MailMarshal") }

// % go test -tags=fuzz -fuzz=FuzzSiftMessagingServer -fuzztime=1m ./message
func FuzzSiftMessagingServer(f *testing.F) { callLhostInquire(f, "MessagingServer") }

// % go test -tags=fuzz -fuzz=FuzzSiftmFILTER -fuzztime=1m ./message
func FuzzSiftmFILTER(f *testing.F) { callLhostInquire(f, "mFILTER") }

// % go test -tags=fuzz -fuzz=FuzzSiftMimecast -fuzztime=1m ./message
func FuzzSiftMimecast(f *testing.F) { callLhostInquire(f, "Mimecast") }

// % go test -tags=fuzz -fuzz=FuzzSiftNotes -fuzztime=1m ./message
func FuzzSiftNotes(f *testing.F) { callLhostInquire(f, "Notes") }

// % go test -tags=fuzz -fuzz=FuzzSiftOpenSMTPD -fuzztime=1m ./message
func FuzzSiftOpenSMTPD(f *testing.F) { callLhostInquire(f, "OpenSMTPD") }

// % go test -tags=fuzz -fuzz=FuzzSiftPostfix -fuzztime=1m ./message
func FuzzSiftPostfix(f *testing.F) { callLhostInquire(f, "Postfix") }

// % go test -tags=fuzz -fuzz=FuzzSiftqmail -fuzztime=1m ./message
func FuzzSiftqmail(f *testing.F) { callLhostInquire(f, "qmail") }

// % go test -tags=fuzz -fuzz=FuzzSiftSendmail -fuzztime=1m ./message
func FuzzSiftSendmail(f *testing.F) { callLhostInquire(f, "Sendmail") }

// % go test -tags=fuzz -fuzz=FuzzSiftTrendMicro -fuzztime=1m ./message
func FuzzSiftTrendMicro(f *testing.F) { callLhostInquire(f, "TrendMicro") }

// % go test -tags=fuzz -fuzz=FuzzSiftV5sendmail -fuzztime=1m ./message
func FuzzSiftV5sendmail(f *testing.F) { callLhostInquire(f, "V5sendmail") }

// % go test -tags=fuzz -fuzz=FuzzSiftVerizon -fuzztime=1m ./message
func FuzzSiftVerizon(f *testing.F) { callLhostInquire(f, "Verizon") }

// % go test -tags=fuzz -fuzz=FuzzSiftX1 -fuzztime=1m ./message
func FuzzSiftX1(f *testing.F) { callLhostInquire(f, "X1") }

// % go test -tags=fuzz -fuzz=FuzzSiftX2 -fuzztime=1m ./message
func FuzzSiftX2(f *testing.F) { callLhostInquire(f, "X2") }

// % go test -tags=fuzz -fuzz=FuzzSiftX3 -fuzztime=1m ./message
func FuzzSiftX3(f *testing.F) { callLhostInquire(f, "X3") }

// % go test -tags=fuzz -fuzz=FuzzSiftX6 -fuzztime=1m ./message
func FuzzSiftX6(f *testing.F) { callLhostInquire(f, "X6") }

// % go test -tags=fuzz -fuzz=FuzzSiftZoho -fuzztime=1m ./message
func FuzzSiftZoho(f *testing.F) { callLhostInquire(f, "Zoho") }

