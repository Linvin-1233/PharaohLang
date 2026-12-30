package maat

import (
	"container/heap"
	"math/big"

	"maat/internal/maat/compiler"
)

type weighing struct {
	due, began *big.Int
	order      int
	answer     compiler.Answer
	denied     []compiler.Name
	value      *big.Int
	index      int
}

type weighingHeap []*weighing

func (h weighingHeap) Len() int { return len(h) }

func (h weighingHeap) Less(i, j int) bool {
	a, b := h[i], h[j]
	if cmp := a.due.Cmp(b.due); cmp != 0 {
		return cmp < 0
	}
	if cmp := a.began.Cmp(b.began); cmp != 0 {
		return cmp < 0
	}
	return a.order < b.order
}

func (h weighingHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
	h[i].index, h[j].index = i, j
}

func (h *weighingHeap) Push(value any) {
	w := value.(*weighing)
	w.index = len(*h)
	*h = append(*h, w)
}

func (h *weighingHeap) Pop() any {
	last := len(*h) - 1
	w := (*h)[last]
	(*h)[last] = nil
	*h = (*h)[:last]
	return w
}

type schedule struct {
	queue   weighingHeap
	waiting map[string]map[*weighing]struct{}
}

func (s *schedule) add(w *weighing) {
	heap.Push(&s.queue, w)
	for _, name := range w.denied {
		if s.waiting[name.Text] == nil {
			s.waiting[name.Text] = make(map[*weighing]struct{})
		}
		s.waiting[name.Text][w] = struct{}{}
	}
}

func (s *schedule) remove(w *weighing) {
	heap.Remove(&s.queue, w.index)
	for _, name := range w.denied {
		delete(s.waiting[name.Text], w)
	}
}

// A weighing is removed as soon as one of its denials becomes false.
func (s *schedule) applyDenials(names map[string]bool) {
	for name := range names {
		for w := range s.waiting[name] {
			s.remove(w)
		}
	}
}
