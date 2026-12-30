package auth

import "testing"

func TestAuthenticate(t *testing.T) {
	if Authenticate("") {
		t.Fatal("empty token accepted")
	}
}
