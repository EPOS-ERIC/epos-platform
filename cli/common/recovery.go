package common

import (
	"errors"
	"fmt"
	"os"

	"github.com/EPOS-ERIC/epos-platform/cli/display"
	"golang.org/x/term"
)

// RecoveryError describes a failed operation with an available recovery action.
type RecoveryError struct {
	Err    error
	Action string
	Run    func() error
}

func (e *RecoveryError) Error() string {
	return e.Err.Error()
}

func (e *RecoveryError) Unwrap() error {
	return e.Err
}

// PromptRecovery handles a CLI recovery decision after reporting an operation error.
func PromptRecovery(err error, recoverOnFailure bool) {
	display.Error("%v", err)
	var recovery *RecoveryError
	if !errors.As(err, &recovery) {
		return
	}

	display.Warn("Operation failed; environment may be in an inconsistent state.")
	confirmed := recoverOnFailure
	if !confirmed {
		if !term.IsTerminal(int(os.Stdin.Fd())) {
			display.Warn("No interactive terminal available; keeping current state. Use --recover-on-failure to recover automatically.")
			return
		}

		var promptErr error
		confirmed, promptErr = Confirm(fmt.Sprintf("%s? (y/n):", recovery.Action))
		if promptErr != nil {
			display.Error("Failed to read confirmation: %v; keeping current state.", promptErr)
			return
		}
	}

	if !confirmed {
		display.Warn("Keeping current state.")
		return
	}

	if recoveryErr := recovery.Run(); recoveryErr != nil {
		display.Error("Recovery failed: %v", recoveryErr)
		return
	}

	display.Done("Recovery completed.")
}
