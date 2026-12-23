package main

import (
	"os"
	"os/exec"
)

func connectPipe(cmd *exec.Cmd, r, w *os.File) error { cmd.ExtraFiles = []*os.File{r, w}; return nil }
