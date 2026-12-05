//go:build fuzz

// Copyright (C) 2026 azumakuniyuki and sisimai development team, All rights reserved.
// This software is distributed under The BSD 2-Clause License.
//  _____         _      ______  _____ ____ ____   ___  _  _  ____  
// |_   _|__  ___| |_   / /  _ \|  ___/ ___|___ \ / _ \| || || ___| 
//   | |/ _ \/ __| __| / /| |_) | |_ | |     __) | | | | || ||___ \ 
//   | |  __/\__ \ |_ / / |  _ <|  _|| |___ / __/| |_| |__   _|__) |
//   |_|\___||___/\__/_/  |_| \_\_|   \____|_____|\___/   |_||____/ 
package rfc2045
import "testing"

// % go test -tags=fuzz -fuzz=FuzzBoundary -fuzztime=1m ./rfc2045
func FuzzBoundary(f *testing.F) {
	boundaries := []string{
		"Apple-Webmail-86--fbc0988c-a2b9-40e6-8247-c75bd48bb471",
		"NNNNNNNNNN-eximdsn-MMMMMMMMMM",
		"aa00220022222222ffeebb",
		"3D&quot;_=3Dneko00022222002202020=3D_&quot;",
		"w5FCkU6I005355.1529066790/nijo.example.jp",
		"--MCBoundary=_14445917231142800",
		"f00000000000.0000000000/mta005.example.jp",
		"_----------=_20000000000000000222",
		"Boundary_(ID_7hQzEdSXieZd+FlerdPjEw)",
		"===============00000000002222200==",
		"--ALT--hCjS0rvuQCSZ8WvPkLXVXwHY6vPMRywU1526973782",
		"----_=_NextPart_000_00000FFFF.00000000",
		"----=_Part_2022220_2022002210.2022000000002",
	}
	for _, e := range boundaries { f.Add(e + "\n") }
	f.Fuzz(func(t *testing.T, text string) { _ = Boundary(text, 1) })
}

