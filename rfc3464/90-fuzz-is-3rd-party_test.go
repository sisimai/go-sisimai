//go:build fuzz

// Copyright (C) 2026 azumakuniyuki and sisimai development team, All rights reserved.
// This software is distributed under The BSD 2-Clause License.
package rfc3464

//  _____         _      ______  _____ ____ _____ _  _    __   _  _   
// |_   _|__  ___| |_   / /  _ \|  ___/ ___|___ /| || |  / /_ | || |  
//   | |/ _ \/ __| __| / /| |_) | |_ | |     |_ \| || |_| '_ \| || |_ 
//   | |  __/\__ \ |_ / / |  _ <|  _|| |___ ___) |__   _| (_) |__   _|
//   |_|\___||___/\__/_/  |_| \_\_|   \____|____/   |_|  \___/   |_|  
import "testing"

// % go test -tags=fuzz -fuzz=FuzzIs3rdParty -fuzztime=1m ./rfc3464
func FuzzIs3rdParty(f *testing.F) {
	stringlist := []string{"AOL", "PowerMTA", "Yandex"}
	for _, e := range stringlist { f.Add(e) }
	f.Fuzz(func(t *testing.T, name string) { _ = is3rdparty(name) })
}

