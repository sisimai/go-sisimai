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

// % go test -tags=fuzz -fuzz=FuzzFind -fuzztime=1m ./smtp/status
func FuzzFind(f *testing.F) {
	for _, e := range SMTPErrors { f.Add(e + "\n") }
	f.Fuzz(func(t *testing.T, mesg string) { _ = Find(mesg, "5") })
}

