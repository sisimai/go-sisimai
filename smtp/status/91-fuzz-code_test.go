//go:build fuzz

// Copyright (C) 2026 azumakuniyuki and sisimai development team, All rights reserved.
// This software is distributed under The BSD 2-Clause License.
//  _____         _      __             _           __   _        _             
// |_   _|__  ___| |_   / /__ _ __ ___ | |_ _ __   / /__| |_ __ _| |_ _   _ ___ 
//   | |/ _ \/ __| __| / / __| '_ ` _ \| __| '_ \ / / __| __/ _` | __| | | / __|
//   | |  __/\__ \ |_ / /\__ \ | | | | | |_| |_) / /\__ \ || (_| | |_| |_| \__ \
//   |_|\___||___/\__/_/ |___/_| |_| |_|\__| .__/_/ |___/\__\__,_|\__|\__,_|___/
//                                         |_|                                  
package status
import "testing"
import "libsisimai.org/sisimai/v5/eb"

// % go test -tags=fuzz -fuzz=FuzzCode -fuzztime=1m ./smtp/status
func FuzzCode(f *testing.F) {
	reasonlist := []string{
		eb.ReAUTH, eb.ReFAMA, eb.ReBLOC, eb.ReBODY, eb.ReSENT, eb.ReSIZE, eb.ReTIME, eb.ReTTLS, eb.ReFEED,
		eb.ReFILT, eb.ReMOVE, eb.ReHOST, eb.ReFULL, eb.ReUNIX, eb.ReINET, eb.RePASS, eb.Re00MX, eb.ReNRFC,
		eb.Re___1, eb.ReWONT, eb.ReFROM, eb.ReQPTR, eb.ReRATE, eb.ReSAFE, eb.ReSPAM, eb.ReSTOP, eb.ReQUIT,
		eb.ReCOMM, eb.RePROC, eb.ReDISK, eb.Re___0, eb.ReUSER, eb.ReAWAY, eb.ReEXEC,
	}
	for _, e := range reasonlist { f.Add(e + "\n") }
	f.Fuzz(func(t *testing.T, name string) { _ = Code(name, true) })
}

