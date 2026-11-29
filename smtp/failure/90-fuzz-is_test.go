//go:build fuzz

// Copyright (C) 2026 azumakuniyuki and sisimai development team, All rights reserved.
// This software is distributed under The BSD 2-Clause License.
//  _____         _      __             _           ____       _ _                
// |_   _|__  ___| |_   / /__ _ __ ___ | |_ _ __   / / _| __ _(_) |_   _ _ __ ___ 
//   | |/ _ \/ __| __| / / __| '_ ` _ \| __| '_ \ / / |_ / _` | | | | | | '__/ _ \
//   | |  __/\__ \ |_ / /\__ \ | | | | | |_| |_) / /|  _| (_| | | | |_| | | |  __/
//   |_|\___||___/\__/_/ |___/_| |_| |_|\__| .__/_/ |_|  \__,_|_|_|\__,_|_|  \___|
//                                         |_|                                    
package failure
import "testing"

// % go test -tags=fuzz -fuzz=FuzzIsPermanent -fuzztime=1m ./smtp/failure
func FuzzIsPermanent(f *testing.F) {
	for _, e := range TempErrors { f.Add(e + "\n") }
	for _, e := range PermErrors { f.Add(e + "\n") }
	for _, e := range IsntErrors { f.Add(e + "\n") }
	for _, e := range IsntBounce { f.Add(e + "\n") }
	f.Fuzz(func(t *testing.T, mesg string) { _ = IsPermanent(mesg) })
}

// % go test -tags=fuzz -fuzz=FuzzIsTemporary -fuzztime=1m ./smtp/failure
func FuzzIsTemporary(f *testing.F) {
	for _, e := range TempErrors { f.Add(e + "\n") }
	for _, e := range PermErrors { f.Add(e + "\n") }
	for _, e := range IsntErrors { f.Add(e + "\n") }
	for _, e := range IsntBounce { f.Add(e + "\n") }
	f.Fuzz(func(t *testing.T, mesg string) { _ = IsTemporary(mesg) })
}

// % go test -tags=fuzz -fuzz=FuzzIsHardBounce -fuzztime=1m ./smtp/failure
func FuzzIsHardBounce(f *testing.F) {
	for _, e := range TempErrors { f.Add(e + "\n") }
	for _, e := range PermErrors { f.Add(e + "\n") }
	for _, e := range IsntErrors { f.Add(e + "\n") }
	for _, e := range IsntBounce { f.Add(e + "\n") }
	f.Fuzz(func(t *testing.T, mesg string) { _ = IsHardBounce("UserUnknown", mesg) })
}

// % go test -tags=fuzz -fuzz=FuzzIsSoftBounce -fuzztime=1m ./smtp/failure
func FuzzIsSoftBounce(f *testing.F) {
	for _, e := range TempErrors { f.Add(e + "\n") }
	for _, e := range PermErrors { f.Add(e + "\n") }
	for _, e := range IsntErrors { f.Add(e + "\n") }
	for _, e := range IsntBounce { f.Add(e + "\n") }
	f.Fuzz(func(t *testing.T, mesg string) { _ = IsSoftBounce("MailboxFull", mesg) })
}

