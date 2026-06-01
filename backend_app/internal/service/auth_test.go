package service

import (
	"strings"
	"testing"
)

func TestValidUsername(t *testing.T) {
	if !ValidUsername("abc") || !ValidUsername("User_12-Name") {
		t.Fatal("valid")
	}
	if ValidUsername("ab") || ValidUsername(strings.Repeat("a", 40)) {
		t.Fatal("length")
	}
	if ValidUsername("bad space") || ValidUsername("bad!") {
		t.Fatal("charset")
	}
}
