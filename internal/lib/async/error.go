package async

import "context"

type ErrorWaiter struct {
	ch chan error
}

func NewErrorWaiter(action func() error) *ErrorWaiter {
	ch := make(chan error, 1)

	go func() {
		defer close(ch)
		ch <- action()
	}()

	return &ErrorWaiter{ch: ch}
}

func (w *ErrorWaiter) Wait(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case err := <-w.ch:
		return err
	}
}
