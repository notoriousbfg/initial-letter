package main

import (
	"math"
	"math/rand"
)

type circle struct {
	c pt
	r float64
}

// field tracks, for every cell of a grid over the decorated area, the
// distance to the nearest thing already drawn. Ornament is grown by
// repeatedly asking for the largest empty circle and filling it.
type field struct {
	x0, y0   float64
	cell     float64
	n        int
	clear    []float64 // distance from cell centre to nearest obstacle surface
	near     []int32   // index of that obstacle
	blocked  []bool    // cell lies inside the letter
	obs      []circle
	maxClear float64 // upper bound on clear[] over unblocked cells
}

func newField(x0, y0, size, cell float64) *field {
	n := int(math.Ceil(size / cell))
	f := &field{x0: x0, y0: y0, cell: cell, n: n, maxClear: 2 * size}
	f.clear = make([]float64, n*n)
	f.near = make([]int32, n*n)
	f.blocked = make([]bool, n*n)
	for i := range f.clear {
		f.clear[i] = 2 * size
	}
	return f
}

func (f *field) centre(i int) pt {
	return pt{f.x0 + (float64(i%f.n)+0.5)*f.cell, f.y0 + (float64(i/f.n)+0.5)*f.cell}
}

// add registers an obstacle and lowers the clearance of the cells around it.
func (f *field) add(c pt, r float64) {
	idx := int32(len(f.obs))
	f.obs = append(f.obs, circle{c, r})
	reach := r + f.maxClear + 2*f.cell
	i0 := max(0, int((c.x-reach-f.x0)/f.cell))
	i1 := min(f.n-1, int((c.x+reach-f.x0)/f.cell))
	j0 := max(0, int((c.y-reach-f.y0)/f.cell))
	j1 := min(f.n-1, int((c.y+reach-f.y0)/f.cell))
	for j := j0; j <= j1; j++ {
		y := f.y0 + (float64(j)+0.5)*f.cell - c.y
		for i := i0; i <= i1; i++ {
			x := f.x0 + (float64(i)+0.5)*f.cell - c.x
			k := j*f.n + i
			if d := math.Sqrt(x*x+y*y) - r; d < f.clear[k] {
				f.clear[k] = d
				f.near[k] = idx
			}
		}
	}
}

// at returns the clearance at p: negative inside the letter or off the field.
func (f *field) at(p pt) float64 {
	i := int(math.Floor((p.x - f.x0) / f.cell))
	j := int(math.Floor((p.y - f.y0) / f.cell))
	if i < 0 || j < 0 || i >= f.n || j >= f.n {
		return -1
	}
	k := j*f.n + i
	if f.blocked[k] {
		return -1
	}
	return f.clear[k]
}

// best finds a (near-)largest empty circle: its centre, radius, the point
// where it touches the nearest obstacle, and that obstacle's index.
func (f *field) best(rng *rand.Rand) (c pt, r float64, contact pt, src int, ok bool) {
	top := -1.0
	for i, v := range f.clear {
		if !f.blocked[i] && v > top {
			top = v
		}
	}
	if top <= 0 {
		return
	}
	f.maxClear = top
	var cand []int
	for i, v := range f.clear {
		if !f.blocked[i] && v >= 0.93*top {
			cand = append(cand, i)
		}
	}
	i := cand[rng.Intn(len(cand))]
	c, r = f.centre(i), f.clear[i]
	o := f.obs[f.near[i]]
	contact = c.add(o.c.sub(c).unit().mul(r))
	return c, r, contact, int(f.near[i]), true
}
