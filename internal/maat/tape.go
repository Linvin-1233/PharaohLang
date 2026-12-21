package maat

import (
	"math"
	"math/big"
)

// Pack the cells around the origin into a small bitset. Only set cells
// outside this window need entries in the sparse maps.
const localRadius = 128

type tape struct {
	head    int64
	far     *big.Int
	local   [2 * localRadius / 64]uint64
	ones    map[int64]bool
	distant map[string]bool
}

// Steps are ±1. While far is in use, head stays at the crossed boundary.
func (t *tape) move(step int64) {
	if t.head != math.MinInt64 && t.head != math.MaxInt64 {
		t.head += step
		return
	}
	t.moveAtBoundary(step)
}

func (t *tape) moveAtBoundary(step int64) {
	if t.far == nil {
		t.far = big.NewInt(t.head)
	}
	t.far.Add(t.far, big.NewInt(step))
	if t.far.IsInt64() {
		t.head = t.far.Int64()
		t.far = nil
	}
}

func (t *tape) isSet() bool {
	if i := uint64(t.head) + localRadius; i < 2*localRadius {
		return t.local[i/64]&(1<<(i%64)) != 0
	}
	if t.far == nil {
		return t.ones[t.head]
	}
	return t.distant[t.far.Text(16)]
}

func (t *tape) flip() {
	if i := uint64(t.head) + localRadius; i < 2*localRadius {
		t.local[i/64] ^= 1 << (i % 64)
		return
	}
	if t.far == nil {
		if t.ones == nil {
			t.ones = make(map[int64]bool)
		}
		toggle(t.ones, t.head)
		return
	}
	if t.distant == nil {
		t.distant = make(map[string]bool)
	}
	toggle(t.distant, t.far.Text(16))
}

func toggle[K comparable](cells map[K]bool, key K) {
	if cells[key] {
		delete(cells, key)
	} else {
		cells[key] = true
	}
}
