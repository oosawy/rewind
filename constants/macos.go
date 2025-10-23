//go:build darwin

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

	HistoryPath = home + "/Library/Application Support/Code/User/History"
}
