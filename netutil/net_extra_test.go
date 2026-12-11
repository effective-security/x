package netutil

import (
	"net"
	"os"
	"syscall"
	"testing"

	"github.com/cockroachdb/errors"
	"github.com/stretchr/testify/assert"
)

// TestIsAddrInUse_True ensures IsAddrInUse detects EADDRINUSE errors.
func TestIsAddrInUse_True(t *testing.T) {
	t.Parallel()
	err := &net.OpError{Err: &os.SyscallError{Err: syscall.EADDRINUSE}}
	assert.True(t, IsAddrInUse(err))
	assert.True(t, IsAddrInUse(errors.Join(err)))
}

// TestIsAddrInUse_FalseCases checks that non EADDRINUSE errors return false.
func TestIsAddrInUse_FalseCases(t *testing.T) {
	t.Parallel()
	assert.False(t, IsAddrInUse(nil))
	assert.False(t, IsAddrInUse(assert.AnError))
}
