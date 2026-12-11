package ticker

import (
	"context"
	"sync"
	"time"

	"github.com/cockroachdb/errors"
)

// Ticker calls a function at the interval. The methods of nil are no-ops.
type Ticker[T any] struct {
	value  T
	count  int
	lock   sync.RWMutex
	cancel context.CancelFunc
	done   chan struct{}
}

// New returns Ticker, that calls run every interval until ctx is done or Stop
// is called. The first call is after the first interval.
// It panics if the interval is not positive or run is nil, see Start.
func New[T any](ctx context.Context, every time.Duration, value T, run func(ctx context.Context, value T, count int)) *Ticker[T] {
	t, err := Start(ctx, every, value, run)
	if err != nil {
		panic(err)
	}
	return t
}

// Start is the same as New, but returns an error instead of panic.
// Use it if the interval is from a config.
func Start[T any](ctx context.Context, every time.Duration, value T, run func(ctx context.Context, value T, count int)) (*Ticker[T], error) {
	if every <= 0 {
		return nil, errors.Errorf("interval must be positive: %s", every)
	}
	if run == nil {
		return nil, errors.New("function is required")
	}

	tickerCtx, cancel := context.WithCancel(ctx)
	t := &Ticker[T]{
		value:  value,
		cancel: cancel,
		done:   make(chan struct{}),
	}

	go func() {
		defer close(t.done)
		defer cancel()

		ticker := time.NewTicker(every)
		defer ticker.Stop()

		for {
			select {
			case <-tickerCtx.Done():
				return
			case <-ticker.C:
				// Check if context is cancelled before executing the callback
				if tickerCtx.Err() != nil {
					return
				}

				t.lock.Lock()
				t.count++
				value := t.value
				count := t.count
				t.lock.Unlock()

				run(tickerCtx, value, count)
			}
		}
	}()

	return t, nil
}

// Stop cancels the context of the function, and no more calls are started.
// It does not wait for the one that is running, see Wait.
func (t *Ticker[T]) Stop() {
	if t == nil || t.cancel == nil {
		return
	}
	t.cancel()
}

// Wait blocks until the ticker is stopped, by Stop or the context, and the
// function is not running. It must not be called from the function.
//
//	t.Stop()
//	t.Wait()
func (t *Ticker[T]) Wait() {
	if t == nil || t.done == nil {
		return
	}
	<-t.done
}

// GetValue returns the value for the next call
func (t *Ticker[T]) GetValue() T {
	if t == nil {
		var empty T
		return empty
	}
	t.lock.RLock()
	defer t.lock.RUnlock()
	return t.value
}

// SetValue sets the value for the next call
func (t *Ticker[T]) SetValue(value T) {
	if t == nil {
		return
	}
	t.lock.Lock()
	defer t.lock.Unlock()
	t.value = value
}

// Count returns the number of calls
func (t *Ticker[T]) Count() int {
	if t == nil {
		return 0
	}
	t.lock.RLock()
	defer t.lock.RUnlock()
	return t.count
}
