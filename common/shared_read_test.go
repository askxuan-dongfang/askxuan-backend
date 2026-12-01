package common

import (
	"context"
	"errors"
	"testing"
)

func TestSharedReadWhileCallerDisconnects(t *testing.T) {
	var reads SharedRead[int]
	started, release := make(chan struct{}), make(chan struct{})
	first := make(chan int, 1)
	go func() {
		value, _ := reads.Do(context.Background(), "same", func(context.Context) (int, error) {
			close(started)
			<-release
			return 3, nil
		})
		first <- value
	}()
	<-started
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := reads.Do(canceled, "same", func(context.Context) (int, error) {
		t.Error("overlapping lookup issued another read")
		return 0, nil
	}); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	close(release)
	if value := <-first; value != 3 {
		t.Fatal(value)
	}
	value, err := reads.Do(context.Background(), "same", func(context.Context) (int, error) { return 4, nil })
	if err != nil || value != 4 {
		t.Fatalf("subsequent lookup returned %d, %v", value, err)
	}
}
