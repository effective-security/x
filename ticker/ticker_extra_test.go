package ticker_test

import (
	"context"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/effective-security/x/ticker"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const interval = time.Minute

func TestStart_Invalid(t *testing.T) {
	t.Parallel()
	run := func(context.Context, string, int) {}

	tcases := []struct {
		name  string
		every time.Duration
		run   func(context.Context, string, int)
		err   string
	}{
		{name: "zero", run: run, err: "interval must be positive: 0s"},
		{name: "negative", every: -time.Second, run: run, err: "interval must be positive: -1s"},
		{name: "no function", every: time.Second, err: "function is required"},
	}
	for _, tc := range tcases {
		t.Run(tc.name, func(t *testing.T) {
			tkr, err := ticker.Start(t.Context(), tc.every, "", tc.run)
			require.EqualError(t, err, tc.err)
			assert.Nil(t, tkr)
			assert.PanicsWithError(t, tc.err, func() {
				ticker.New(t.Context(), tc.every, "", tc.run)
			})
		})
	}
}

func TestStart(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		type call struct {
			value string
			count int
			at    time.Duration
		}
		started := time.Now()
		var calls []call
		tkr, err := ticker.Start(t.Context(), interval, "one", func(_ context.Context, value string, count int) {
			calls = append(calls, call{value: value, count: count, at: time.Since(started)})
		})
		require.NoError(t, err)

		time.Sleep(interval + time.Second)
		synctest.Wait()
		tkr.SetValue("two")
		time.Sleep(interval)
		tkr.Stop()
		tkr.Wait()
		time.Sleep(10 * interval)

		assert.Equal(t, []call{
			{value: "one", count: 1, at: interval},
			{value: "two", count: 2, at: 2 * interval},
		}, calls)
		assert.Equal(t, 2, tkr.Count())

		// can be repeated
		tkr.Stop()
		tkr.Wait()
	})
}

func TestWait(t *testing.T) {
	t.Run("running", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			var done atomic.Bool
			tkr := ticker.New(t.Context(), interval, 0, func(ctx context.Context, _, _ int) {
				// it's canceled by Stop, and takes time to finish
				<-ctx.Done()
				time.Sleep(time.Second)
				done.Store(true)
			})
			time.Sleep(interval + time.Second)
			tkr.Stop()
			assert.False(t, done.Load())
			tkr.Wait()
			assert.True(t, done.Load())
		})
	})

	t.Run("context", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			tkr := ticker.New(ctx, interval, 0, func(context.Context, int, int) {})
			cancel()
			tkr.Wait()
		})
	})

	t.Run("nil", func(t *testing.T) {
		var tkr *ticker.Ticker[string]
		tkr.Stop()
		tkr.Wait()
		// not started
		tkr = &ticker.Ticker[string]{}
		tkr.Stop()
		tkr.Wait()
	})
}
