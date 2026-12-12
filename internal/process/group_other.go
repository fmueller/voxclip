//go:build !unix

package process

import "os/exec"

func Isolate(cmd *exec.Cmd) {}

func Kill(cmd *exec.Cmd) error {
	return cmd.Process.Kill()
}
