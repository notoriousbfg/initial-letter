package main

import (
	"fmt"
	"math"
	"math/rand"
)

// gap is the black space kept between neighbouring white shapes.
const gap = 3.5

// grower fills the field with vine scrolls. Each call to grow takes the
// largest empty circle left on the field and puts something in it: a spiral
// stem with leaves and a flower when the circle is big, a single leaflet when
// it is small, a berry when it is tiny. Because the largest empty circle
// always touches something already drawn, each new stem starts tangent to an
// older one (or to the letter, or the frame) and so appears to branch from it.
type grower struct {
	f      *field
	rng    *rand.Rand
	groups [][]string // SVG elements, one group per ornament, oldest first

	// Stems that sprout from the letter may first wrap around it: a band
	// drawn over the letter that vanishes behind its far edge.
	letter             *glyph
	letterLo, letterHi int // obstacle indices belonging to the letter's edge
	wraps              []string
	wrapPts            []pt // centrelines of the wraps so far, to keep them apart
}

func (g *grower) grow() {
	for i := 0; i < 5000; i++ {
		c, r, contact, src, ok := g.f.best(g.rng)
		if !ok || r < 6 {
			return
		}
		switch {
		case r >= 22:
			g.curl(c, r, contact, src >= g.letterLo && src < g.letterHi)
		case r >= 9:
			g.leaflet(c, r, contact)
		default:
			g.berry(c, r-gap)
		}
	}
}

func (g *grower) emit(elems ...string) { g.groups = append(g.groups, elems) }

func (g *grower) berry(c pt, r float64) {
	g.f.add(c, r)
	g.emit(fmt.Sprintf(`<circle cx="%s" cy="%s" r="%s"/>`, num(c.x), num(c.y), num(r)))
}

// leaflet draws a single small leaf sprouting from the contact point across
// the empty circle.
func (g *grower) leaflet(c pt, r float64, contact pt) {
	l := leaf{
		base: contact,
		ang:  c.sub(contact).angle() + (g.rng.Float64()-0.5)*0.5,
		L:    2*r - gap - 1,
		bend: (g.rng.Float64() - 0.5) * 1.6,
		peak: 0.8,
	}
	l.W = min(0.3*l.L, r-gap)
	g.addLeaf(l)
	g.emit(l.svg(false))
}

// curl draws a spiral stem inside the empty circle (c, r), starting at the
// contact point and winding inwards, with leaves along it and a flower at
// its tip.
func (g *grower) curl(c pt, r float64, contact pt, onLetter bool) {
	rng := g.rng
	big := r >= 32
	inward := c.sub(contact).unit()
	a0 := contact.sub(c).angle()
	h0 := clamp(r*0.11, 3, 11) // half width at the root
	h1 := h0 * 0.45            // and at the tip
	turn := (1.0 + 0.4*rng.Float64()) * math.Pi
	if big {
		turn = (1.2 + 0.4*rng.Float64()) * math.Pi
	}
	rEnd := r * (0.46 + 0.08*rng.Float64())
	rStart := r + 1.5 // root tucked just under whatever it grows from
	n := int(r*turn/3) + 12
	half := func(i int) float64 { return h0 + (h1-h0)*float64(i)/float64(n-1) }
	spiral := func(dir float64) []pt {
		pts := make([]pt, n)
		for i := range pts {
			t := float64(i) / float64(n-1)
			pts[i] = c.add(polar(a0+dir*turn*t, rStart*math.Pow(rEnd/rStart, t)))
		}
		return pts
	}

	// Wind in whichever direction collides least with what is already there.
	var pts []pt
	dir, bestPen := 1.0, math.Inf(1)
	for _, d := range []float64{1, -1} {
		cand := spiral(d)
		pen := rng.Float64() * 0.5
		for i := n / 8; i < n; i++ {
			pen += max(0, half(i)+gap-g.f.at(cand[i]))
		}
		if pen < bestPen {
			dir, bestPen, pts = d, pen, cand
		}
	}

	tangent := func(i int) pt {
		return pts[min(i+1, n-1)].sub(pts[max(i-1, 0)]).unit()
	}
	tip, tipDir := pts[n-1], tangent(n-1)
	// The outline needs far fewer points than the collision samples.
	var mid []pt
	var midHalf []float64
	for i := 0; i < n; i += 3 {
		mid, midHalf = append(mid, pts[i]), append(midHalf, half(i))
	}
	mid, midHalf = append(mid, tip), append(midHalf, h1)
	stem := `<path d="` + smoothClosed(ribbon(mid, midHalf, true)) + `"/>`
	for i := 0; i < n; i++ {
		g.f.add(pts[i], half(i))
	}
	if onLetter && big && len(g.wraps) < 5 {
		g.wrap(c, contact, mid, midHalf)
	}

	// Reserve the flower's space before the leaves take it.
	inward = c.sub(tip).unit()
	flower := g.flower(tip, tipDir.mul(0.6).add(inward.mul(0.8)).unit(), h1, min(r*0.5, 80))

	var leaves []string
	if big {
		spacing := clamp(r*0.3, 16, 45)
		next, arc := spacing*0.7, 0.0
		side := dir // +1/-1: first leaf on the outside of the curve
		for i := 1; i < n*9/10; i++ {
			arc += pts[i].dist(pts[i-1])
			if arc < next {
				continue
			}
			next += spacing * (0.8 + 0.4*rng.Float64())
			t := tangent(i)
			normal := pt{-t.y, t.x}.mul(-side)
			var bestLeaf *leaf
			for try := 0; try < 4; try++ {
				l := leaf{
					base:  pts[i].add(normal.mul(half(i) * 0.3)),
					ang:   t.angle() - side*(0.7+0.5*rng.Float64()),
					bend:  side * (rng.Float64()*1.5 - 0.9),
					peak:  0.65,
					lobes: true,
					hug:   half(i) + 1.5,
				}
				for l.L = clamp(r*0.7, 12, 95); l.L >= 11; l.L *= 0.86 {
					l.W = l.L * (0.2 + 0.06*rng.Float64())
					if g.fits(l) {
						break
					}
				}
				if l.L >= 11 && (bestLeaf == nil || l.L > bestLeaf.L) {
					bestLeaf = &l
				}
			}
			if bestLeaf != nil {
				g.addLeaf(*bestLeaf)
				leaves = append(leaves, bestLeaf.svg(true))
			}
			side = -side
		}
	}

	g.emit(append(append(leaves, stem), flower...)...)
}

// ribbon returns the outline of a band of varying half width along a
// centreline: out along one side, optionally round a pointed tip, and back.
func ribbon(mid []pt, half []float64, pointed bool) []pt {
	n := len(mid)
	out := make([]pt, 0, 2*n+1)
	normal := func(i int) pt {
		t := mid[min(i+1, n-1)].sub(mid[max(i-1, 0)]).unit()
		return pt{-t.y, t.x}.mul(half[i])
	}
	for i := 0; i < n; i++ {
		out = append(out, mid[i].add(normal(i)))
	}
	if pointed {
		out = append(out, mid[n-1].add(mid[n-1].sub(mid[n-2]).unit().mul(half[n-1])))
	}
	for i := n - 1; i >= 0; i-- {
		out = append(out, mid[i].sub(normal(i)))
	}
	return out
}

// wrap extends a stem rooted on the letter backwards across the letter's
// stroke, so that it seems to come round from behind. mid is the stem's
// centreline, starting at its root.
func (g *grower) wrap(c, contact pt, mid []pt, half []float64) {
	const step, radius, maxTurn = 3.0, 38.0, 1.05
	into := contact.sub(c).unit() // from the root into the letter
	back := mid[0].sub(mid[1]).unit()
	sign := 1.0
	if back.x*into.y-back.y*into.x < 0 {
		sign = -1
	}
	// Walk backwards from the root, turning into the letter, until we come
	// out of its far side.
	p := mid[0]
	path := []pt{p}
	for s := step; ; s += step {
		p = p.add(polar(back.angle()+sign*min(s/radius, maxTurn), step))
		path = append(path, p)
		in := g.letter.inside(p)
		if s > 15 && !in {
			break
		}
		if (s > 12 && s <= 15 && !in) || s > 220 || g.f.at(p) > 1e6 {
			return // never really entered the letter, or never left it
		}
	}
	for _, p := range path {
		for _, q := range g.wrapPts {
			if p.dist(q) < 60 {
				return // too close to another wrap
			}
		}
	}
	g.wrapPts = append(g.wrapPts, path...)
	last := path[len(path)-1]
	path = append(path, last.add(last.sub(path[len(path)-2]).unit().mul(6)))

	// Band = the walk reversed, plus the first stretch of the stem so the
	// join at the root is seamless.
	var band []pt
	var bandHalf []float64
	for i := len(path) - 1; i > 0; i-- {
		band, bandHalf = append(band, path[i]), append(bandHalf, half[0])
	}
	for i := 0; i < len(mid) && mid[i].dist(mid[0]) < 30; i++ {
		band, bandHalf = append(band, mid[i]), append(bandHalf, half[i])
	}
	id := fmt.Sprintf("wrap%d", len(g.wraps))
	g.wraps = append(g.wraps, fmt.Sprintf(
		`<clipPath id="%s"><use href="#letter"/><circle cx="%s" cy="%s" r="16"/></clipPath>`+
			`<path clip-path="url(#%s)" d="%s"/>`,
		id, num(mid[0].x), num(mid[0].y), id, smoothClosed(ribbon(band, bandHalf, false))))
}

// flower places the largest bloom that fits ahead of a stem tip and returns
// its SVG elements.
func (g *grower) flower(tip, dir pt, tipHalf, maxR float64) []string {
	var rho float64
	var c pt
	found := false
search:
	for rho = maxR; rho >= 3; rho *= 0.88 {
		c = tip.add(dir.mul(0.75 * rho))
		if g.f.at(c) < 0.75*rho-tipHalf-1.5 {
			continue
		}
		for a := -1.8; a <= 1.8; a += 0.4 {
			if g.f.at(c.add(polar(dir.angle()+a, rho))) < 1 {
				continue search
			}
		}
		found = true
		break
	}
	if !found {
		return nil
	}
	g.f.add(c, rho)
	if rho < 7 {
		return []string{fmt.Sprintf(`<circle cx="%s" cy="%s" r="%s"/>`, num(c.x), num(c.y), num(max(rho, 2.5)))}
	}

	var out []string
	a := dir.angle()
	if rho >= 22 && g.rng.Intn(3) == 0 {
		// Rosette: two rings of petals seen face on.
		n := 5 + g.rng.Intn(3)
		a += g.rng.Float64()
		for ring, scale := range []float64{0.98, 0.58} {
			for i := 0; i < n; i++ {
				l := leaf{
					base: c,
					ang:  a + (float64(i)+0.5*float64(ring))*2*math.Pi/float64(n),
					L:    rho * scale,
					peak: 1.5,
				}
				l.W = l.L * 0.42
				out = append(out, l.svg(ring == 0))
			}
		}
		out = append(out,
			fmt.Sprintf(`<circle cx="%s" cy="%s" r="%s"/>`, num(c.x), num(c.y), num(rho*0.17)),
			fmt.Sprintf(`<circle cx="%s" cy="%s" r="%s" fill="#000"/>`, num(c.x), num(c.y), num(rho*0.07)))
		return out
	}

	// Tulip: a fan of petals opening away from the stem, outermost first.
	spread := []float64{1.75, -1.75, 1.15, -1.15, 0.55, -0.55, 0}
	if rho < 22 {
		spread = []float64{0.6, -0.6, 0}
	}
	for _, th := range spread {
		// Length of the chord from the tip to the edge of the bloom's circle.
		s, co := math.Sin(th), math.Cos(th)
		l := leaf{
			base: tip,
			ang:  a + th,
			L:    rho * 0.97 * (0.75*co + math.Sqrt(1-0.5625*s*s)),
			bend: -th * 0.45,
			peak: 1.25,
		}
		l.W = l.L * 0.27
		out = append(out, l.svg(rho >= 22))
	}
	return out
}

// leaf is a pointed blade growing from base along a gently curving axis. It
// serves for leaves, leaflets and petals alike.
type leaf struct {
	base  pt
	ang   float64 // heading at the base
	L, W  float64 // length and maximum half width
	bend  float64 // total change of heading from base to tip
	peak  float64 // <1 puts the widest point near the base, >1 near the tip
	lobes bool    // serrated, acanthus-like edge
	hug   float64 // half width of the stem it grows from, if any
}

func (l leaf) width(u float64) float64 {
	return l.W * math.Sin(math.Pi*math.Pow(u, l.peak))
}

// axis returns n+1 points along the midrib and the heading at each.
func (l leaf) axis(n int) ([]pt, []float64) {
	pts := make([]pt, n+1)
	angs := make([]float64, n+1)
	p := l.base
	for i := 0; i <= n; i++ {
		a := l.ang + l.bend*float64(i)/float64(n)
		pts[i], angs[i] = p, a
		p = p.add(polar(a, l.L/float64(n)))
	}
	return pts, angs
}

func (l leaf) svg(vein bool) string {
	n := 4
	if l.L > 45 {
		n = 8
	}
	lobeCount := 0.0
	if l.lobes && l.L > 26 {
		lobeCount = math.Round(clamp(l.L/14, 3, 5))
		n = int(lobeCount) * 5
	}
	pts, angs := l.axis(n)
	left := make([]pt, 0, n)
	right := make([]pt, 0, n)
	for i := 1; i < n; i++ {
		u := float64(i) / float64(n)
		w := l.width(u)
		if lobeCount > 0 {
			// Each lobe swells, then is cut back sharply towards the midrib.
			_, s := math.Modf(u * lobeCount)
			w *= 1 - 0.45*s*s
		}
		nrm := polar(angs[i]+math.Pi/2, w)
		left = append(left, pts[i].add(nrm))
		right = append(right, pts[i].sub(nrm))
	}
	// Up one edge to a sharp tip and back down the other.
	up := append(append([]pt{l.base}, left...), pts[n])
	down := []pt{pts[n]}
	for i := len(right) - 1; i >= 0; i-- {
		down = append(down, right[i])
	}
	down = append(down, l.base)
	s := `<path d="M` + l.base.String() + smoothOpen(up) + smoothOpen(down) + `Z"/>`
	if vein && l.W > 3.5 {
		s += fmt.Sprintf(`<path fill="none" stroke-linecap="round" d="%s" stroke-width="%s"/>`,
			polyline(pts[(n+7)/8:n*2/3+1]), num(clamp(l.W*0.14, 1, 2.6)))
	}
	return s
}

// fits reports whether the leaf can be drawn without running into anything.
// Close to its base it is allowed to hug the stem it grows from.
func (g *grower) fits(l leaf) bool {
	const n = 12
	pts, _ := l.axis(n)
	for i := 1; i <= n; i++ {
		u := float64(i) / n
		if g.f.at(pts[i]) < min(l.width(u)+gap, 0.55*u*l.L-l.hug) {
			return false
		}
	}
	return true
}

func (g *grower) addLeaf(l leaf) {
	n := int(l.L/2.5) + 4
	pts, _ := l.axis(n)
	for i := 1; i <= n; i++ {
		g.f.add(pts[i], l.width(float64(i)/float64(n)))
	}
}
