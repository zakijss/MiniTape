//go:build !linux

package main

import "syscall"

// setScheduling is Linux only; elsewhere (tests on a computer) the
// fallback to a raised priority is taken.
func setScheduling(pid, policy, prio int) error { return syscall.ENOSYS }
