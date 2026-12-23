package main

import (
	"fmt"
	"os"
	"os/exec"
	"syscall"
)

func connectPipe(cmd *exec.Cmd, r, w *os.File) error {
	handles := []syscall.Handle{syscall.Handle(r.Fd()), syscall.Handle(w.Fd())}
	for _, h := range handles {
		if e := syscall.SetHandleInformation(h, syscall.HANDLE_FLAG_INHERIT, syscall.HANDLE_FLAG_INHERIT); e != nil {
			return e
		}
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{AdditionalInheritedHandles: handles}
	cmd.Args = append(cmd.Args, fmt.Sprintf("--remote-debugging-io-pipes=%d,%d", handles[0], handles[1]))
	return nil
}
