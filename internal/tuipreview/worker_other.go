//go:build !darwin

package tuipreview

import (
	"context"
	"errors"
)

func terminalWorker(context.Context) error { return errors.New("the developer preview requires macOS") }
