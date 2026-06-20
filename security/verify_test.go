package security

import (
	"testing"
)

func TestVerifyDependencies_GoModVerifyPasses(t *testing.T) {
	err := VerifyDependencies()
	if err != nil {
		t.Errorf("VerifyDependencies() failed: %v", err)
	}
}
