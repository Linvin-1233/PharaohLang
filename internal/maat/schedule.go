package maat

import (
	"container/heap"
	"math/big"

	"maat/internal/maat/compiler"
)

type promise struct {
	due, made *big.Int // made is nil for a chord of the opening
	order     int
	action    compiler.Action
	absent    []compiler.Name
	value     *big.Int
	index     int
}

type promiseHeap []*promise

func (h promiseHeap) Len() int { return len(h) }

func (h promiseHeap) Less(i, j int) bool {
	a, b := h[i], h[j]
	if cmp := a.due.Cmp(b.due); cmp != 0 {
		return cmp < 0
	}
	if a.made == nil || b.made == nil {
		return a.made == nil && b.made != nil
	}
	if cmp := a.made.Cmp(b.made); cmp != 0 {
		return cmp < 0
	}
	return a.order < b.order
}

func (h promiseHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
	h[i].index, h[j].index = i, j
}

func (h *promiseHeap) Push(value any) {
	p := value.(*promise)
	p.index = len(*h)
	*h = append(*h, p)
}

func (h *promiseHeap) Pop() any {
	last := len(*h) - 1
	p := (*h)[last]
	(*h)[last] = nil
	*h = (*h)[:last]
	return p
}

type schedule struct {
	queue   promiseHeap
	waiting map[string]map[*promise]struct{}
}

func (s *schedule) add(p *promise) {
	heap.Push(&s.queue, p)
	for _, name := range p.absent {
		if s.waiting[name.Text] == nil {
			s.waiting[name.Text] = make(map[*promise]struct{})
		}
		s.waiting[name.Text][p] = struct{}{}
	}
}

func (s *schedule) remove(p *promise) {
	heap.Remove(&s.queue, p.index)
	for _, name := range p.absent {
		delete(s.waiting[name.Text], p)
	}
}

// A broken promise is removed at once, even if its due breath is far away.
func (s *schedule) breakPromises(names map[string]bool) {
	for name := range names {
		for p := range s.waiting[name] {
			s.remove(p)
		}
	}
}
