package server

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
)

// SFTPServerCommand is the hidden sshole subcommand that serves SFTP over
// stdin/stdout, like OpenSSH's sftp-server.
const SFTPServerCommand = "sftp-server"

// runSFTP serves an "sftp" subsystem request by running this executable as
// an sftp-server child process started in workDir. A separate process, as
// in OpenSSH, lets relative paths resolve against workDir through the OS's
// own path rules without changing the main process's working directory.
func runSFTP(ch ssh.Channel, workDir string) int {
	exe, err := os.Executable()
	if err != nil {
		fmt.Fprintf(ch.Stderr(), "sshole: locate executable: %v\n", err)
		return 1
	}
	cmd := exec.Command(exe, SFTPServerCommand)
	cmd.Dir = workDir
	return runProcess(ch, cmd)
}

// ServeSFTPStdio serves SFTP on stdin/stdout until the client closes the
// session. Paths are resolved by the OS relative to the process's working
// directory, and on Windows "/" lists the available drives.
// Only SFTP traffic may be written to stdout.
func ServeSFTPStdio() error {
	// Full filesystem access (no RootFS chroot).
	srv, err := sftp.NewServer(stdio{}, sftp.WindowsRootEnumeratesDrives())
	if err != nil {
		return err
	}
	return srv.Serve()
}

// stdio joins stdin and stdout into the io.ReadWriteCloser sftp.NewServer
// expects.
type stdio struct{}

func (stdio) Read(p []byte) (int, error)  { return os.Stdin.Read(p) }
func (stdio) Write(p []byte) (int, error) { return os.Stdout.Write(p) }
func (stdio) Close() error {
	err := os.Stdin.Close()
	if err2 := os.Stdout.Close(); err == nil {
		err = err2
	}
	return err
}
