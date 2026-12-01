package rpcclient

import (
	"context"
	"sync/atomic"
	"testing"

	masterrpc "github.com/askxuan/booking-service/rpc/master"
	"google.golang.org/grpc"
)

type waitingDirectory struct {
	entered chan struct{}
	release chan struct{}
	calls   atomic.Int32
}

func (d *waitingDirectory) GetBookingMaster(ctx context.Context, _ *masterrpc.GetBookingMasterReq, _ ...grpc.CallOption) (*masterrpc.BookingMaster, error) {
	count := d.calls.Add(1)
	if count == 1 {
		close(d.entered)
	}
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-d.release:
		return &masterrpc.BookingMaster{Id: int64(count)}, nil
	}
}
func TestConcurrentMasterLookupDoesNotCacheOrCancelAnotherCaller(t *testing.T) {
	upstream := &waitingDirectory{entered: make(chan struct{}), release: make(chan struct{})}
	client := masterClient{client: upstream}
	first := make(chan error, 1)
	go func() { _, err := client.GetByCode(context.Background(), "M1"); first <- err }()
	<-upstream.entered
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := client.GetByCode(canceled, "M1"); err != context.Canceled {
		t.Fatal(err)
	}
	close(upstream.release)
	if err := <-first; err != nil {
		t.Fatal(err)
	}
	if upstream.calls.Load() != 1 {
		t.Fatal("overlapping reads issued multiple directory requests")
	}
	next, err := client.GetByCode(context.Background(), "M1")
	if err != nil || next.Id != 2 {
		t.Fatal("new read reused an old result", next, err)
	}
}
