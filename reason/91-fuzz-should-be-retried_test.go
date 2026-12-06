//go:build fuzz

//  _____         _      __                              
// |_   _|__  ___| |_   / / __ ___  __ _ ___  ___  _ __  
//   | |/ _ \/ __| __| / / '__/ _ \/ _` / __|/ _ \| '_ \ 
//   | |  __/\__ \ |_ / /| | |  __/ (_| \__ \ (_) | | | |
//   |_|\___||___/\__/_/ |_|  \___|\__,_|___/\___/|_| |_|
package reason
import "testing"

// % go test -tags=fuzz -fuzz=FuzzShouldBeRetried -fuzztime=1m ./reason
func FuzzShouldBeRetried(f *testing.F) {
	for _, e := range Availables { f.Add(e) }
	f.Fuzz(func(t *testing.T, name string) { _ = ShouldBeRetried(name) })
}

