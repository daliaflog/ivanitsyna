package hw05parallelexecution

import (
	"errors"
	"sync"
)

var ErrErrorsLimitExceeded = errors.New("errors limit exceeded")

var ErrInvalidWorkers = errors.New("worker count must be positive")

type Task func() error

type errorLimit struct {
	mu          sync.Mutex
	failed, max int
	done        chan struct{}
}

// record закрывает канал остановки только при достижении лимита.
func (l *errorLimit) record() {
	l.mu.Lock()
	defer l.mu.Unlock()

	l.failed++
	if l.failed == l.max {
		close(l.done)
	}
}

// Run starts tasks in n goroutines and stops its work when receiving m errors from tasks.
func Run(tasks []Task, n, m int) error {
	if n <= 0 {
		return ErrInvalidWorkers
	}

	jobs := make(chan Task)
	limit := errorLimit{max: m, done: make(chan struct{})}
	var wg sync.WaitGroup

	wg.Add(n)
	for range n {
		go func() {
			defer wg.Done()

			for task := range jobs {
				select {
				case <-limit.done:
					return
				default:
				}

				if err := task(); err != nil && m > 0 {
					limit.record()
				}
			}
		}()
	}

dispatch:
	for _, task := range tasks {
		select {
		case <-limit.done:
			break dispatch
		case jobs <- task:
		}
	}
	close(jobs)
	wg.Wait()

	select {
	case <-limit.done:
		return ErrErrorsLimitExceeded
	default:
		return nil
	}
}
