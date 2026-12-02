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

// % go test -tags=fuzz -fuzz=FuzzIsExplicit -fuzztime=1m ./smtp/status
func FuzzIsExplicit(f *testing.F) {
	for _, e := range []string{"2", "4", "5"} {
		for _, a := range []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9"} {
			f.Add(e + "." + a + "." + "25")
		}
	}
	f.Fuzz(func(t *testing.T, code string) { _ = IsExplicit(code) })
}

// % go test -tags=fuzz -fuzz=FuzzIsAmbiguous -fuzztime=1m ./smtp/status
func FuzzIsAmbiguous(f *testing.F) {
	for _, e := range []string{"2", "4", "5"} {
		for _, a := range []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9"} {
			f.Add(e + "." + a + "." + "25")
		}
	}
	f.Fuzz(func(t *testing.T, code string) { _ = IsAmbiguous(code) })
}
