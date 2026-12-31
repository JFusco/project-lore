//go:build !linux && !darwin

package connection

import "os/exec"

func runWriter(*exec.Cmd) error { return errConnection }
