//go:build win

package path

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
	HistoryPath = home + "\\AppData\\Roaming\\Code\\User\\History"
}
