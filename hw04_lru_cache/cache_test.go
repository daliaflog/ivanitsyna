package hw04lrucache

import (
	"math/rand"
	"strconv"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCache(t *testing.T) {
	t.Run("empty cache", func(t *testing.T) {
		c := NewCache(10)

		_, ok := c.Get("aaa")
		require.False(t, ok)

		_, ok = c.Get("bbb")
		require.False(t, ok)
	})

	t.Run("simple", func(t *testing.T) {
		c := NewCache(5)

		wasInCache := c.Set("aaa", 100)
		require.False(t, wasInCache)

		wasInCache = c.Set("bbb", 200)
		require.False(t, wasInCache)

		val, ok := c.Get("aaa")
		require.True(t, ok)
		require.Equal(t, 100, val)

		val, ok = c.Get("bbb")
		require.True(t, ok)
		require.Equal(t, 200, val)

		wasInCache = c.Set("aaa", 300)
		require.True(t, wasInCache)

		val, ok = c.Get("aaa")
		require.True(t, ok)
		require.Equal(t, 300, val)

		val, ok = c.Get("ccc")
		require.False(t, ok)
		require.Nil(t, val)
	})

	t.Run("purge logic", func(t *testing.T) {
		c := NewCache(3)

		for _, key := range []Key{"a", "b", "c", "d"} {
			require.False(t, c.Set(key, key))
		}

		_, ok := c.Get("a")

		require.False(t, ok)
		require.True(t, c.Set("b", 42))
		c.Get("c")
		c.Set("e", nil)
		_, ok = c.Get("d")

		require.False(t, ok)
		v, ok := c.Get("b")

		require.True(t, ok)
		require.Equal(t, 42, v)
		v, ok = c.Get("e")

		require.True(t, ok)
		require.Nil(t, v)
		c.Clear()

		require.False(t, c.Set("b", 1))
	})
}

func TestCacheMultithreading(t *testing.T) {
	c := NewCache(10)
	wg := &sync.WaitGroup{}
	wg.Add(2)

	go func() {
		defer wg.Done()
		for i := 0; i < 1_000_000; i++ {
			c.Set(Key(strconv.Itoa(i)), i)
		}
	}()

	go func() {
		defer wg.Done()
		for i := 0; i < 1_000_000; i++ {
			c.Get(Key(strconv.Itoa(rand.Intn(1_000_000))))
		}
	}()

	wg.Wait()

	v, ok := c.Get(Key(strconv.Itoa(999_999)))

	require.True(t, ok)
	require.Equal(t, 999_999, v)
}

func TestDisabledCache(t *testing.T) {
	for _, n := range []int{-1, 0} {
		c := NewCache(n)

		require.False(t, c.Set("", 1))
		_, ok := c.Get("")

		require.False(t, ok)
	}
}

func TestConcurrentClear(t *testing.T) {
	c := NewCache(10)
	var wg sync.WaitGroup

	wg.Add(2)
	go func() {
		defer wg.Done()

		for range 100 {
			c.Clear()
		}
	}()

	go func() {
		defer wg.Done()

		for range 100 {
			c.Set("key", 1)
			c.Get("key")
		}
	}()

	wg.Wait()
	c.Clear()

	require.False(t, c.Set("key", 1))
}

type trackedList struct {
	List
	peak int
}

func (l *trackedList) PushFront(value any) *ListItem {
	item := l.List.PushFront(value)
	l.peak = max(l.peak, l.Len())

	return item
}

func TestEvictBeforeInsert(t *testing.T) {
	queue := &trackedList{List: NewList()}
	c := &lruCache{capacity: 1, queue: queue, items: make(map[Key]*ListItem)}

	require.False(t, c.Set("a", 1))
	require.True(t, c.Set("a", 2))
	require.False(t, c.Set("b", 3))

	require.Equal(t, 1, queue.peak)
	_, ok := c.Get("a")
	require.False(t, ok)

	value, ok := c.Get("b")
	require.True(t, ok)
	require.Equal(t, 3, value)
}
