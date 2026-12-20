package format

import (
	"context"
	"errors"
	"testing"
)

func TestNodePromiseFailAfterNilSendOrNilFailDoesNotPanic(t *testing.T) {
	ctx := context.Background()

	// Send(nil) fulfills the promise; a subsequent Fail must be silently dropped,
	// not panic with "close of closed channel".
	p1 := NewNodePromise(ctx)
	p1.Send(nil)
	p1.Fail(errors.New("late error"))
	nd, err := p1.Get(ctx)
	if nd != nil || err != nil {
		t.Fatalf("expected (nil, nil), got (%v, %v)", nd, err)
	}

	// Fail(nil) closes the promise; a subsequent Fail must also be silently dropped.
	p2 := NewNodePromise(ctx)
	p2.Fail(nil)
	p2.Fail(errors.New("second error"))
	nd, err = p2.Get(ctx)
	if nd != nil || err != nil {
		t.Fatalf("expected (nil, nil), got (%v, %v)", nd, err)
	}
}
