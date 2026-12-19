//go:build windows

package common

import "os/exec"

func configureNATSCommand(cmd *exec.Cmd) {
	cmd.WaitDelay = natsWaitDelay
}
