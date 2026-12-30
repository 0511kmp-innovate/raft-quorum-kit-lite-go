package engine

import "container/list"

type lruEntry struct { key string; val interface{} }
type BoundedLruCache struct { cap int; ll *list.List; idx map[string]*list.Element; Evictions int }
func NewBoundedLruCache(cap int) *BoundedLruCache { return &BoundedLruCache{cap: cap, ll: list.New(), idx: map[string]*list.Element{}} }
func (c *BoundedLruCache) Get(key string) (interface{}, bool) {
	if el, ok := c.idx[key]; ok { c.ll.MoveToFront(el); return el.Value.(*lruEntry).val, true }
	return nil, false
}
func (c *BoundedLruCache) Put(key string, val interface{}) {
	if el, ok := c.idx[key]; ok { el.Value.(*lruEntry).val = val; c.ll.MoveToFront(el); return }
	if c.ll.Len() >= c.cap { back := c.ll.Back(); if back != nil { c.ll.Remove(back); delete(c.idx, back.Value.(*lruEntry).key); c.Evictions++ } }
	el := c.ll.PushFront(&lruEntry{key: key, val: val}); c.idx[key] = el
}
