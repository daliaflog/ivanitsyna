package hw04lrucache

import "sync"

type Key string

type Cache interface {
	Set(key Key, value interface{}) bool
	Get(key Key) (interface{}, bool)
	Clear()
}

type lruCache struct {
	mu sync.Mutex

	capacity int
	queue    List
	items    map[Key]*ListItem
}

func NewCache(capacity int) Cache {
	return &lruCache{
		capacity: capacity,
		queue:    NewList(),
		items:    make(map[Key]*ListItem),
	}
}

type entry struct {
	key   Key
	value any
}

func (c *lruCache) Set(key Key, value any) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.capacity <= 0 {
		return false
	}
	e := entry{key, value}
	if i, ok := c.items[key]; ok {
		i.Value = e
		c.queue.MoveToFront(i)
		return true
	}
	c.items[key] = c.queue.PushFront(e)
	if c.queue.Len() > c.capacity {
		last := c.queue.Back()
		delete(c.items, last.Value.(entry).key)
		c.queue.Remove(last)
	}
	return false
}

func (c *lruCache) Get(key Key) (any, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	i, ok := c.items[key]
	if !ok {
		return nil, false
	}
	c.queue.MoveToFront(i)
	return i.Value.(entry).value, true
}

func (c *lruCache) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.queue = NewList()
	c.items = make(map[Key]*ListItem)
}
