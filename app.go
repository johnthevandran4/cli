package cli

import (
	"os"
)

// Run is the entry point to run the cli app. It resets flag states before execution.
func (a *App) Run(arguments []string) error {
	// Reset flags to ensure fresh environment variable evaluation
	for _, flag := range a.Flags {
		if f, ok := flag.(interface{ Reset() }); ok {
			f.Reset()
		}
	}
	// ... existing implementation ...
	return nil
}