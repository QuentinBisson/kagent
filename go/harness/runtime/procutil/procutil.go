// Package procutil provides process, output capture, and private-file helpers for Harness runtimes.
package procutil

import (
	"os"
	"os/exec"

	"github.com/kagent-dev/kagent/go/harness/internal/utils"
)

// BoundedBuffer retains a limited prefix of process output while reporting
// every write as consumed.
type BoundedBuffer = utils.BoundedBuffer

// NewBoundedBuffer returns an empty buffer that retains the first limit bytes.
func NewBoundedBuffer(limit int) *BoundedBuffer {
	return utils.NewBoundedBuffer(limit)
}

// EnsurePrivateDir creates path if needed and sets its permissions to 0700.
// The final path component must be a directory and cannot be a symlink.
func EnsurePrivateDir(path string) error {
	return utils.EnsurePrivateDir(path)
}

// ReplacePrivateFile uses EnsurePrivateDir on the parent directory and replaces
// path by renaming a file with mode 0600 into place.
func ReplacePrivateFile(path string, contents []byte) error {
	return utils.ReplacePrivateFile(path, contents)
}

// ConfigureProcessGroup configures command to lead a new process group on Unix.
// Call it before starting command. On other platforms it has no effect.
func ConfigureProcessGroup(command *exec.Cmd) {
	utils.ConfigureProcessGroup(command)
}

// TerminateProcessGroup sends SIGTERM to the group led by process on Unix.
// On other platforms it kills process.
func TerminateProcessGroup(process *os.Process) error {
	return utils.TerminateProcessGroup(process)
}

// KillProcessGroup sends SIGKILL to the group led by process on Unix.
// On other platforms it kills process.
func KillProcessGroup(process *os.Process) error {
	return utils.KillProcessGroup(process)
}
