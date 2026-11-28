package main

import (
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
