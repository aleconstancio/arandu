package security

import (
	"bytes"
	"fmt"
	"os/exec"
)

func VerifyDependencies() error {
	cmd := exec.Command("go", "mod", "verify")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("go mod verify failed: %w\n%s", err, stderr.String())
	}
	return nil
}
