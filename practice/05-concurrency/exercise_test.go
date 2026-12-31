package concurrency

import (
	"context"
	"testing"
	"time"
)

func TestCount(t *testing.T) {
	for _, tc := range []struct {
		workers, increments, want int
	}{
		{4, 3, 12},
		{1, 5, 5},
		{32, 1000, 32000},
		{0, 5, 0},
		{5, 0, 0},
		{-1, 5, 0},
		{5, -1, 0},
	} {
		if got := Count(tc.workers, tc.increments); got != tc.want {
			t.Errorf("Count(%d, %d) = %d, want %d", tc.workers, tc.increments, got, tc.want)
		}
	}
}

func TestSumUntilDoneClosed(t *testing.T) {
	for _, tc := range []struct {
		values []int
		want   int
	}{
		{nil, 0},
		{[]int{3, 5}, 8},
		{[]int{4, 0, -6}, -2},
	} {
		input := make(chan int, len(tc.values))
		for _, value := range tc.values {
			input <- value
		}
		close(input)
		sum, err := SumUntilDone(context.Background(), input)
		if sum != tc.want || err != nil {
			t.Errorf("SumUntilDone(%v) = (%d, %v), want (%d, nil)", tc.values, sum, err, tc.want)
		}
	}
}

func TestSumUntilDoneCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	input := make(chan int)
	defer close(input)
	type result struct {
		sum int
		err error
	}
	done := make(chan result, 1)
	go func() {
		sum, err := SumUntilDone(ctx, input)
		done <- result{sum, err}
	}()

	// 无缓冲通道确保两个数都已被接收，再发出取消信号。
	timeout := time.After(2 * time.Second)
	for _, value := range []int{3, 5} {
		select {
		case input <- value:
		case got := <-done:
			t.Fatalf("returned before cancellation: %+v", got)
		case <-timeout:
			t.Fatalf("timed out sending %d", value)
		}
	}
	cancel()
	select {
	case got := <-done:
		if got.sum != 8 || got.err != context.Canceled {
			t.Errorf("got (%d, %v), want (8, context.Canceled)", got.sum, got.err)
		}
	case <-timeout:
		t.Fatal("did not return after cancellation")
	}
}

func TestSumUntilDoneDeadline(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 0)
	defer cancel()
	sum, err := SumUntilDone(ctx, nil)
	if sum != 0 || err != context.DeadlineExceeded {
		t.Errorf("got (%d, %v), want (0, context.DeadlineExceeded)", sum, err)
	}
}
