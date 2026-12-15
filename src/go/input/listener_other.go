//go:build !linux && !windows && !darwin

package input

import (
	"fmt"
	"runtime"
)

type platformState struct{}

func (l *Listener) startPlatform() error {
	return fmt.Errorf("global input capture is not supported on %s", runtime.GOOS)
}

func (l *Listener) stopPlatform() {}
