//go:build linux

package constants

import (
	"fmt"
	"os"
)

var (
	HistoryPath string
)

func init() {
	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Printf("Failed to get user home directory: %v\n", err)
	}

	vscodeServer := home + "/.vscode-server"
	if _, err := os.Stat(vscodeServer); err == nil {
		HistoryPath = vscodeServer + "/data/User/History"
		return
	}

	HistoryPath = home + "/.config/Code/User/History"
}
