//go:build fuzz

// Copyright (C) 2026 azumakuniyuki and sisimai development team, All rights reserved.
// This software is distributed under The BSD 2-Clause License.
//  _____         _      __             _           __              _       
// |_   _|__  ___| |_   / /__ _ __ ___ | |_ _ __   / / __ ___ _ __ | |_   _ 
//   | |/ _ \/ __| __| / / __| '_ ` _ \| __| '_ \ / / '__/ _ \ '_ \| | | | |
//   | |  __/\__ \ |_ / /\__ \ | | | | | |_| |_) / /| | |  __/ |_) | | |_| |
//   |_|\___||___/\__/_/ |___/_| |_| |_|\__| .__/_/ |_|  \___| .__/|_|\__, |
//                                         |_|               |_|      |___/ 
package reply
import "testing"

// % go test -tags=fuzz -fuzz=FuzzAssociatedWith -fuzztime=1m ./smtp/reply
func FuzzAssociatedWith(f *testing.F) {
	for _, e := range replycode2 { f.Add(e + "\n") }
	for _, e := range replycode4 { f.Add(e + "\n") }
	for _, e := range replycode5 { f.Add(e + "\n") }
	for a, _ := range associated { f.Add(a + "\n") }
	f.Fuzz(func(t *testing.T, code string) { _ = AssociatedWith(code) })
}

