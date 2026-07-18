package random

import (
	"testing"
)

func TestGetSecureRandom(t *testing.T) {
	val1, err := GetSecureRandom()
	if err != nil {
		t.Fatalf("error 1: %v", err)
	}

	val2, err := GetSecureRandom()
	if err != nil {
		t.Fatalf("error 2: %v", err)
	}

	if val1 == val2 {
		t.Errorf("Critical error: function returned identical values (%d == %d). Numbers are not random!", val1, val2)
	}
}