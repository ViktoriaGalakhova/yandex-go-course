//go:build !solution

package lrucache

import "container/list"

type LruCache struct {
	capacity  int
	hashTable map[int]*list.Element
	doubleLL  *list.List
}
type entry struct {
	key   int
	value int
}

func New(cap int) Cache {
	return &LruCache{
		capacity:  cap,
		hashTable: make(map[int]*list.Element, cap),
		doubleLL:  list.New(),
	}
}

func (c *LruCache) Get(key int) (int, bool) {
	if elem, ok := c.hashTable[key]; ok {
		c.doubleLL.MoveToFront(elem)
		return elem.Value.(*entry).value, true
	} else {
		return 0, false
	}
}

func (c *LruCache) Set(key, value int) {
	if elem, ok := c.hashTable[key]; ok {
		elem.Value.(*entry).value = value
		c.doubleLL.MoveToFront(elem)
		return
	}
	ent := &entry{key, value}
	c.hashTable[key] = c.doubleLL.PushFront(ent)
	if c.doubleLL.Len() > c.capacity {
		lastElement := c.doubleLL.Back()
		delete(c.hashTable, lastElement.Value.(*entry).key)
		c.doubleLL.Remove(lastElement)
	}
}

func (c *LruCache) Range(f func(key, value int) bool) {
	for elem := c.doubleLL.Back(); elem != nil; elem = elem.Prev() {
		ent := elem.Value.(*entry)
		if !f(ent.key, ent.value) {
			break
		}
	}
}

func (c *LruCache) Clear() {
	c.hashTable = make(map[int]*list.Element, c.capacity)
	c.doubleLL.Init()
}
