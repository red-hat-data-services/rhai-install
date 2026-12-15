//go:build unix

package cli

import "syscall"

// Opening a named pipe must not wait for a writer before the regular-file check.
const nonblock = syscall.O_NONBLOCK
