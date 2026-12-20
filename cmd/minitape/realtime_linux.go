package main

import (
	"os/exec"
	"syscall"
	"unsafe"
)

// setScheduling sets the scheduling policy of process pid (its main
// thread, as chrt -p does).
func setScheduling(pid, policy, prio int) error {
	param := struct{ prio int32 }{int32(prio)}
	_, _, errno := syscall.RawSyscall(syscall.SYS_SCHED_SETSCHEDULER, uintptr(pid), uintptr(policy), uintptr(unsafe.Pointer(&param)))
	if errno != 0 {
		return errno
	}
	return nil
}

// dieWithParent has the kernel kill ffplay when the daemon dies, even by
// SIGKILL, where its own clean-up can't run. (Strictly, when the thread that
// started it ends; Go keeps its threads, and the next daemon's start clears
// any ffplay that still slips through, see orphanFfplays.)
func dieWithParent(c *exec.Cmd) {
	c.SysProcAttr = &syscall.SysProcAttr{Pdeathsig: syscall.SIGKILL}
}
