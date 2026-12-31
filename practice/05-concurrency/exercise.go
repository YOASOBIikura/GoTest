package concurrency

import "context"

func Count(workers, increments int) int {
	// TODO: 用 WaitGroup 和 Mutex 完成并发计数。
	return 0
}

func SumUntilDone(ctx context.Context, input <-chan int) (int, error) {
	// TODO: 累加输入，处理关闭和取消。
	return 0, nil
}
