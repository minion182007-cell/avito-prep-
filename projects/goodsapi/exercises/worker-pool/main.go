package main

import (
	"context"
	"fmt"
	"sync"
)

func worker(ctx context.Context, jobs chan int, wg *sync.WaitGroup) {
	defer wg.Done()
	for {
		select {
		case job, ok := <-jobs:
			if !ok {
				return
			}
			fmt.Println("Получена задача:", job)

		case <-ctx.Done():
			return
		}

	}
}

func main() {
	ctx, cansel := context.WithCancel(context.Background())
	defer cansel()

	const workers = 3

	var wg sync.WaitGroup
	wg.Add(workers)
	jobs := make(chan int, 10)
	for i := 0; i < workers; i++ {
		go worker(ctx, jobs, &wg)
	}
	cansel()
	for i := 1; i <= 10; i++ {
		jobs <- i
	}
	close(jobs)
	wg.Wait()

}
