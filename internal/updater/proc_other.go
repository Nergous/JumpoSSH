//go:build !windows && !unix

package updater

import "os/exec"

func detach(cmd *exec.Cmd) {}
