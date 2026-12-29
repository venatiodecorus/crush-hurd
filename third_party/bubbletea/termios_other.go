//go:build !windows && !darwin && !dragonfly && !freebsd && !hurd && !linux && !solaris && !aix

package tea

import "github.com/charmbracelet/x/term"

func (*Program) checkOptimizedMovements(*term.State) {}
