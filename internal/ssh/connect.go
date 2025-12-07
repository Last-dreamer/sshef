package ssh

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strconv"

	"github.com/Last-dreamer/sshef/internal/config"
)

func Connect(conn *config.Connection) error {
	args := []string{}

	// Add port if not default
	if conn.Port != 22 && conn.Port != 0 {
		args = append(args, "-p", strconv.Itoa(conn.Port))
	}

	// Add identity file if specified
	if conn.KeyPath != "" {
		args = append(args, "-i", conn.KeyPath)
	}

	// Build the connection string
	target := fmt.Sprintf("%s@%s", conn.User, conn.Host)
	args = append(args, target)

	// Create the command
	cmd := exec.Command("ssh", args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	// Handle password authentication
	if conn.Password != "" {
		if runtime.GOOS == "windows" {
			// On Windows, we can't easily do password auth automatically
			// The user will be prompted by OpenSSH
			fmt.Println("⚠️  Note: Password will be prompted by OpenSSH")
			fmt.Println("   For automatic login, consider using SSH keys instead")
			fmt.Println("")
		} else {
			// On Linux/macOS, check if sshpass is installed
			if _, err := exec.LookPath("sshpass"); err != nil {
				fmt.Println("⚠️  Warning: sshpass not installed. Install it for password authentication:")
				fmt.Println("   Ubuntu/Debian: apt install sshpass")
				fmt.Println("   macOS: brew install hudochenkov/sshpass/sshpass")
				fmt.Println("")
				fmt.Println("Attempting connection without password...")
			} else {
				// Use sshpass for password authentication
				sshArgs := append([]string{"-p", conn.Password, "ssh"}, args...)
				cmd = exec.Command("sshpass", sshArgs...)
				cmd.Stdin = os.Stdin
				cmd.Stdout = os.Stdout
				cmd.Stderr = os.Stderr
			}
		}
	}

	return cmd.Run()
}

func TestConnection(conn *config.Connection) error {
	args := []string{"-o", "ConnectTimeout=5", "-o", "BatchMode=yes"}

	if conn.Port != 22 && conn.Port != 0 {
		args = append(args, "-p", strconv.Itoa(conn.Port))
	}

	if conn.KeyPath != "" {
		args = append(args, "-i", conn.KeyPath)
	}

	target := fmt.Sprintf("%s@%s", conn.User, conn.Host)
	args = append(args, target, "echo", "ok")

	cmd := exec.Command("ssh", args...)
	return cmd.Run()
}
