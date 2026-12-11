//go:build unix

package procutil_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/kagent-dev/kagent/go/harness/runtime/procutil"
)

func TestReplacePrivateFileIsOwnerOnly(t *testing.T) {
	path := filepath.Join(t.TempDir(), "private", "config.json")

	require.NoError(t, procutil.ReplacePrivateFile(path, []byte("one")))
	require.NoError(t, procutil.ReplacePrivateFile(path, []byte("two")))

	contents, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, "two", string(contents))
	info, err := os.Stat(path)
	require.NoError(t, err)
	require.Equal(t, os.FileMode(0o600), info.Mode().Perm())
	dir, err := os.Stat(filepath.Dir(path))
	require.NoError(t, err)
	require.Equal(t, os.FileMode(0o700), dir.Mode().Perm())
}

func TestEnsurePrivateDirRejectsASymlink(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "target")
	require.NoError(t, os.Mkdir(target, 0o700))
	link := filepath.Join(root, "link")
	require.NoError(t, os.Symlink(target, link))

	require.Error(t, procutil.EnsurePrivateDir(link))
}

func TestBoundedBufferKeepsThePrefix(t *testing.T) {
	buffer := procutil.NewBoundedBuffer(3)

	written, err := buffer.Write([]byte("abcdef"))
	require.NoError(t, err)
	require.Equal(t, 6, written)
	require.Equal(t, "abc", buffer.String())
}

func TestProcessGroupSignals(t *testing.T) {
	for _, scenario := range []struct {
		name   string
		signal func(*os.Process) error
		want   syscall.Signal
	}{
		{"terminate", procutil.TerminateProcessGroup, syscall.SIGTERM},
		{"kill", procutil.KillProcessGroup, syscall.SIGKILL},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			command := exec.CommandContext(t.Context(), "sleep", "5")
			procutil.ConfigureProcessGroup(command)
			require.NoError(t, command.Start())
			signalErr := scenario.signal(command.Process)
			waitErr := command.Wait()

			require.NoError(t, signalErr)
			var exitErr *exec.ExitError
			require.ErrorAs(t, waitErr, &exitErr)
			status := exitErr.Sys().(syscall.WaitStatus)
			require.Equal(t, scenario.want, status.Signal())
		})
	}
}
