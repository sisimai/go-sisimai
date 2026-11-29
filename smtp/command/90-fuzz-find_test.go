//go:build fuzz

// Copyright (C) 2026 azumakuniyuki and sisimai development team, All rights reserved.
// This software is distributed under The BSD 2-Clause License.
//  _____         _      __             _           __                                            _ 
// |_   _|__  ___| |_   / /__ _ __ ___ | |_ _ __   / /__ ___  _ __ ___  _ __ ___   __ _ _ __   __| |
//   | |/ _ \/ __| __| / / __| '_ ` _ \| __| '_ \ / / __/ _ \| '_ ` _ \| '_ ` _ \ / _` | '_ \ / _` |
//   | |  __/\__ \ |_ / /\__ \ | | | | | |_| |_) / / (_| (_) | | | | | | | | | | | (_| | | | | (_| |
//   |_|\___||___/\__/_/ |___/_| |_| |_|\__| .__/_/ \___\___/|_| |_| |_|_| |_| |_|\__,_|_| |_|\__,_|
//                                         |_|                                                      
package command
import "testing"

// % go test -tags=fuzz -fuzz=FuzzFind -fuzztime=1m ./smtp/command
func FuzzFind(f *testing.F) {
	for _, e := range SMTPErrors { for _, v := range e { f.Add(v + "\n") } }
	for _, e := range IsntErrors { f.Add(e + "\n") }
	f.Fuzz(func(t *testing.T, comm string) { _ = Find(comm) })
}

