package hw05parallelexecution

import (
	"errors"
	"fmt"
	"math/rand"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.uber.org/goleak"
)

func TestRun(t *testing.T) {
	defer goleak.VerifyNone(t)

	t.Run("if were errors in first M tasks, than finished not more N+M tasks", func(t *testing.T) {
		tasksCount := 50
		tasks := make([]Task, 0, tasksCount)

		var runTasksCount int32

		for i := 0; i < tasksCount; i++ {
			err := fmt.Errorf("error from task %d", i)
			tasks = append(tasks, func() error {
				time.Sleep(time.Millisecond * time.Duration(rand.Intn(100)))
				atomic.AddInt32(&runTasksCount, 1)
				return err
			})
		}

		workersCount := 10
		maxErrorsCount := 23
		err := Run(tasks, workersCount, maxErrorsCount)

		require.Truef(t, errors.Is(err, ErrErrorsLimitExceeded), "actual err - %v", err)
		require.LessOrEqual(t, runTasksCount, int32(workersCount+maxErrorsCount), "extra tasks were started")
	})

	t.Run("tasks without errors", func(t *testing.T) {
		tasksCount := 50
		tasks := make([]Task, 0, tasksCount)

		var runTasksCount int32
		var sumTime time.Duration

		for i := 0; i < tasksCount; i++ {
			taskSleep := time.Millisecond * time.Duration(rand.Intn(100))
			sumTime += taskSleep

			tasks = append(tasks, func() error {
				time.Sleep(taskSleep)
				atomic.AddInt32(&runTasksCount, 1)
				return nil
			})
		}

		workersCount := 5
		maxErrorsCount := 1

		start := time.Now()
		err := Run(tasks, workersCount, maxErrorsCount)
		elapsedTime := time.Since(start)
		require.NoError(t, err)

		require.Equal(t, int32(tasksCount), runTasksCount, "not all tasks were completed")
		require.LessOrEqual(t, int64(elapsedTime), int64(sumTime/2), "tasks were run sequentially?")
	})
}

func TestLimits(t *testing.T) {
	for _, tc := range []struct {
		limit, want int
		err         error
	}{
		{-1, 3, nil},
		{0, 3, nil},
		{1, 1, ErrErrorsLimitExceeded},
		{2, 2, ErrErrorsLimitExceeded},
		{3, 3, ErrErrorsLimitExceeded},
		{4, 3, nil},
	} {
		calls := 0
		fail := func() error { calls++; return ErrErrorsLimitExceeded }

		require.ErrorIs(t, Run([]Task{fail, fail, fail}, 1, tc.limit), tc.err)
		require.Equal(t, tc.want, calls)
	}

	require.ErrorIs(t, Run(nil, -1, 1), ErrInvalidWorkers)
	require.ErrorIs(t, Run(nil, 0, 1), ErrInvalidWorkers)
	require.NoError(t, Run(nil, 4, 1))
	require.NoError(t, Run([]Task{func() error { return nil }}, 5, 1))
}

func TestConcurrentFailures(t *testing.T) {
	defer goleak.VerifyNone(t)

	started := make(chan struct{}, 2)
	release := make(chan struct{})
	fail := func() error {
		started <- struct{}{}
		<-release

		return errors.New("ошибка задачи")
	}

	result := make(chan error, 1)
	go func() { result <- Run([]Task{fail, fail, fail}, 2, 1) }()

	for range 2 {
		select {
		case <-started:
		case <-time.After(time.Second):
			close(release)
			t.Fatal("задачи не запустились параллельно")
		}
	}
	close(release)

	require.ErrorIs(t, <-result, ErrErrorsLimitExceeded)
	require.Empty(t, started)
}
