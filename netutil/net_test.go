package netutil

import (
	"context"
	"net"
	"strconv"
	"testing"
	"testing/synctest"
	"time"

	"github.com/cockroachdb/errors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIsAddrInUse(t *testing.T) {
	t.Parallel()
	assert.False(t, IsAddrInUse(errors.Errorf("not")))
}

func TestReservePort(t *testing.T) {
	t.Parallel()
	l, port, err := ReservePort("")
	require.NoError(t, err)
	defer func() { _ = l.Close() }()
	assert.NotZero(t, port)

	// nobody else can listen on it
	addr := net.JoinHostPort("localhost", strconv.Itoa(port))
	_, err = net.Listen("tcp", addr)
	require.Error(t, err)
	assert.True(t, IsAddrInUse(err))

	// after it's closed, the port is free
	require.NoError(t, l.Close())
	l2, err := net.Listen("tcp", addr)
	require.NoError(t, err)
	require.NoError(t, l2.Close())
}

func TestReservePort_Error(t *testing.T) {
	t.Parallel()
	_, _, err := ReservePort("no-such-host")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "unable to resolve TCP address for host no-such-host")

	// not an address of the host, from TEST-NET-1
	l, port, err := ReservePort("192.0.2.1")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "unable to listen on 192.0.2.1:0")
	assert.Nil(t, l)
	assert.Zero(t, port)
}

func TestWaitForNetworkContext(t *testing.T) {
	const ip = "10.0.0.1"
	noNetwork := errors.New("no network")

	// getIP returns a function that fails the specified number of times
	getIP := func(failures int) (func() (string, error), *int) {
		calls := 0
		return func() (string, error) {
			calls++
			if calls <= failures {
				return "", noNetwork
			}
			return ip, nil
		}, &calls
	}

	t.Run("available", func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		// it's checked, even if the context is done
		fn, calls := getIP(0)
		res, err := waitForIP(ctx, fn)
		require.NoError(t, err)
		assert.Equal(t, ip, res)
		assert.Equal(t, 1, *calls)

		res, err = WaitForNetworkContext(t.Context())
		require.NoError(t, err)
		assert.NotEmpty(t, res)
	})

	t.Run("later", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			started := time.Now()
			fn, calls := getIP(3)
			res, err := waitForIP(t.Context(), fn)
			require.NoError(t, err)
			assert.Equal(t, ip, res)
			assert.Equal(t, 4, *calls)
			assert.Equal(t, 3*networkPollInterval, time.Since(started))
		})
	})

	t.Run("timeout", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			started := time.Now()
			const timeout = 2500 * time.Millisecond
			ctx, cancel := context.WithTimeout(t.Context(), timeout)
			defer cancel()
			fn, calls := getIP(100)
			_, err := waitForIP(ctx, fn)
			assert.EqualError(t, err, "network is not available: no network: context deadline exceeded")
			require.ErrorIs(t, err, context.DeadlineExceeded)
			assert.Equal(t, 3, *calls)
			assert.Equal(t, timeout, time.Since(started))
		})
	})

	t.Run("canceled", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			time.AfterFunc(100*time.Millisecond, cancel)
			started := time.Now()
			fn, _ := getIP(100)
			_, err := waitForIP(ctx, fn)
			require.ErrorIs(t, err, context.Canceled)
			assert.Equal(t, 100*time.Millisecond, time.Since(started))
		})
	})
}
