//go:build !windows

package ui

import "os"

// EnableEscapes has nothing to do here: these terminals obey escape sequences.
func EnableEscapes(*os.File) (restore func()) { return func() {} }
