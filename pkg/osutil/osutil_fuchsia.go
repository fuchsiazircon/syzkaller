// Copyright 2017 syzkaller project authors. All rights reserved.
// Use of this source code is governed by Apache 2 LICENSE that can be found in the LICENSE file.

// +build fuchsia,!appengine

package osutil

import (
	"fmt"
	"os"
	"os/exec"
	"syscall"
	"syscall/zx"
)

func HandleInterrupts(shutdown chan struct{}) {
}

func UmountAll(dir string) {
}

func CreateMemMappedFile(size int) (f *os.File, mem []byte, err error) {
	return nil, nil, fmt.Errorf("CreateMemMappedFile is not implemented")
}

func CloseMemMappedFile(f *os.File, mem []byte) error {
	return fmt.Errorf("CloseMemMappedFile is not implemented")
}

func ProcessExitStatus(ps *os.ProcessState) int {
	// TODO: can be extracted from ExitStatus string.
	return 0
}

func ProcessSignal(p *os.Process, sig int) bool {
	return false
}

func prolongPipe(r, w *os.File) {
}

func Sandbox(cmd *exec.Cmd, user, net bool) error {
	return nil
}

func SandboxChown(file string) error {
	return nil
}

func setPdeathsig(cmd *exec.Cmd) {
}

// setNewJob creates a new job to start the command in.
// This prevents the default behavior (spawning a second process in the
// same job as the manager), which thus prevents executor processes from
// accidentally killing the manager's job.
func SetNewJob(cmd *exec.Cmd) {
	var job zx.Handle
	zx.Sys_job_create(os.Job_default(), 0, &job)
	cmd.SysProcAttr = &syscall.SysProcAttr {Job: job,}
}