package main

import (
	"container/list"
	"strings"
)

type History struct {
	list    *list.List
	index   map[string]*list.Element
	curr    *list.Element
	maxSize int
}

func NewHistory(maxSize int) *History {
	return &History{
		list:    list.New(),
		index:   make(map[string]*list.Element),
		maxSize: maxSize,
	}
}

func (h *History) Add(cmd string) {
	cmd = strings.TrimSpace(cmd)
	if cmd == "" {
		return
	}

	// If exists, move to front (most recent)
	if elem, exists := h.index[cmd]; exists {
		h.list.MoveToFront(elem)
	} else {
		elem := h.list.PushFront(cmd)
		h.index[cmd] = elem
		if h.list.Len() > h.maxSize {
			oldest := h.list.Back()
			if oldest != nil {
				delete(h.index, oldest.Value.(string))
				h.list.Remove(oldest)
			}
		}
	}
	h.ResetCursor()
}

func (h *History) ResetCursor() {
	h.curr = nil
}

// Up returns the older command in history.
func (h *History) Up() (string, bool) {
	if h.list.Len() == 0 {
		return "", false
	}
	if h.curr == nil {
		h.curr = h.list.Front()
	} else if h.curr.Next() != nil {
		h.curr = h.curr.Next()
	}
	return h.curr.Value.(string), true
}

// Down returns the newer command, or "" when returning to a fresh prompt.
func (h *History) Down() (string, bool) {
	if h.curr == nil {
		return "", false
	}
	if h.curr.Prev() != nil {
		h.curr = h.curr.Prev()
		return h.curr.Value.(string), true
	}
	h.curr = nil
	return "", true
}

// All returns history from oldest to newest (for the `history` builtin).
func (h *History) All() []string {
	out := make([]string, 0, h.list.Len())
	for e := h.list.Back(); e != nil; e = e.Prev() {
		out = append(out, e.Value.(string))
	}
	return out
}