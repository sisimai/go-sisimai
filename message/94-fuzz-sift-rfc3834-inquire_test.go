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
import "strconv"
import "path/filepath"
import "libsisimai.org/sisimai/v5/rfc3834"

// % go test -tags=fuzz -fuzz=FuzzSiftRFC3834 -fuzztime=1m ./message
func FuzzSiftRFC3834(f *testing.F) {
	emailfile0 := filepath.Join("..", "set-of-emails", "maildir", "bsd", "rfc3834-0")
	for j := 1; j < 5; j++ {
		payload, nyaan := os.ReadFile(emailfile0 + strconv.Itoa(j) + ".eml")
		if nyaan != nil || len(payload) < 1 { continue }
		f.Add(string(payload))
	}
	f.Fuzz(func(t *testing.T, data string) {
		mesg := Rise(&data, nil); if mesg == nil || mesg.IsEmpty() == true { return }
		_ = rfc3834.Inquire(mesg)
	})
}

