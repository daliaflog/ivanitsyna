package hw05parallelexecution

import (
	"errors"
	"sync"
)

var ErrErrorsLimitExceeded = errors.New("errors limit exceeded")

var ErrInvalidWorkers = errors.New("worker count must be positive")

type Task func() error

// Run starts tasks in n goroutines and stops its work when receiving m errors from tasks.
func Run(tasks []Task, n, m int) error {
	if n <= 0 {
		return ErrInvalidWorkers
	}

	var mu sync.Mutex
	var wg sync.WaitGroup

	next, failed := 0, 0
	reached := func() bool { return m > 0 && failed >= m }

	worker := func() {
		defer wg.Done()

		mu.Lock()
		defer mu.Unlock()

		for next < len(tasks) && !reached() {
			task := tasks[next]
			next++

			mu.Unlock()
			err := task()
			mu.Lock()

			if err != nil {
				failed++
			}
		}
	}

	wg.Add(n)

	for range n {
		go worker()
	}

	wg.Wait()

	if reached() {
		return ErrErrorsLimitExceeded
	}

	return nil
}
