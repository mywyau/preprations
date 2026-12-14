package main

import (
	"context"
	"fmt"
	"sort"
	"sync"
	"time"
)

const workerCount = 3

type result struct {
	input  int
	square int
}

func squareBatch(ctx context.Context, inputs []int) ([]result, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	jobs := make(chan int)
	results := make(chan result)

	var workers sync.WaitGroup
	for i := 0; i < workerCount; i++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			for input := range jobs {
				select {
				case results <- result{input: input, square: input * input}:
				case <-ctx.Done():
					return
				}
			}
		}()
	}

	go func() {
		defer close(jobs)
		for _, input := range inputs {
			select {
			case jobs <- input:
			case <-ctx.Done():
				return
			}
		}
	}()

	go func() {
		workers.Wait()
		close(results)
	}()

	var batch []result
	for item := range results {
		batch = append(batch, item)
	}
	if len(batch) != len(inputs) {
		return nil, ctx.Err()
	}
	return batch, nil
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	batch, err := squareBatch(ctx, []int{4, 1, 3, 2})
	if err != nil {
		fmt.Println(err)
		return
	}
	sort.Slice(batch, func(i, j int) bool {
		return batch[i].input < batch[j].input
	})
	for _, item := range batch {
		fmt.Printf("%d squared is %d\n", item.input, item.square)
	}
}
