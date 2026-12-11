package netutil

import (
	"syscall"

	"github.com/cockroachdb/errors"
)

// IsAddrInUse checks whether the given error indicates "address in use"
func IsAddrInUse(err error) bool {
	return errors.Is(err, syscall.EADDRINUSE)
}
