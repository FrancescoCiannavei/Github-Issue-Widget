package utils

import (
	"os"

	"fyne.io/fyne/v2"
)

// Token prefers stored preferences, which is the only path available on
// Android, and falls back to the environment for desktop development.
func Token(a fyne.App) string {
	if t := a.Preferences().String("github_token"); t != "" {
		return t
	}

	return os.Getenv("GITHUB_TOKEN")
}
