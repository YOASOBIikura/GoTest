package concurrency

import (
	"context"
	"sync"
)

func Count(workers, increments int) int {
	// TODO: 用 WaitGroup 和 Mutex 完成并发计数。
	res := 0
	if workers <= 0 || increments <= 0 {
		return res
	}
	var wg sync.WaitGroup
	var mu sync.Mutex
	for i := 0; i < workers; i++ {
		wg.Go(func() {
			for j := 0; j < increments; j++ {
				mu.Lock()
				res++
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	return res
}

func SumUntilDone(ctx context.Context, input <-chan int) (int, error) {
	// TODO: 累加输入，处理关闭和取消。
	res := 0
	for {
		select {
		case num, ok := <-input:
			if ok {
				res += num
			} else {
				return res, nil
			}
		case <-ctx.Done():
			return res, ctx.Err()
		}
	}
}
