package main

import (
	"math"
	"strconv"
	"strings"
)

type pt struct{ x, y float64 }

func (p pt) add(q pt) pt              { return pt{p.x + q.x, p.y + q.y} }
func (p pt) sub(q pt) pt              { return pt{p.x - q.x, p.y - q.y} }
func (p pt) mul(k float64) pt         { return pt{p.x * k, p.y * k} }
func (p pt) dist(q pt) float64        { return math.Hypot(p.x-q.x, p.y-q.y) }
func polar(a, r float64) pt           { return pt{r * math.Cos(a), r * math.Sin(a)} }
func (p pt) angle() float64           { return math.Atan2(p.y, p.x) }
func clamp(v, lo, hi float64) float64 { return math.Max(lo, math.Min(hi, v)) }

func (p pt) unit() pt {
	d := math.Hypot(p.x, p.y)
	if d < 1e-9 {
		return pt{1, 0}
	}
	return pt{p.x / d, p.y / d}
}

// num formats a coordinate compactly.
func num(v float64) string {
	s := strconv.FormatFloat(v, 'f', 1, 64)
	s = strings.TrimSuffix(s, ".0")
	if s == "-0" {
		return "0"
	}
	return s
}

func (p pt) String() string { return num(p.x) + " " + num(p.y) }

// smoothClosed returns SVG path data for a closed Catmull-Rom spline through
// pts, expressed as cubic Béziers.
func smoothClosed(pts []pt) string {
	n := len(pts)
	var b strings.Builder
	b.WriteString("M" + pts[0].String())
	for i := 0; i < n; i++ {
		p0, p1, p2, p3 := pts[(i+n-1)%n], pts[i], pts[(i+1)%n], pts[(i+2)%n]
		c1 := p1.add(p2.sub(p0).mul(1.0 / 6))
		c2 := p2.sub(p3.sub(p1).mul(1.0 / 6))
		b.WriteString("C" + c1.String() + " " + c2.String() + " " + p2.String())
	}
	b.WriteString("Z")
	return b.String()
}

// smoothOpen returns path data continuing from pts[0] (which must already be
// the current point) along a Catmull-Rom spline through the remaining points.
// Unlike smoothClosed it leaves a sharp corner at either end.
func smoothOpen(pts []pt) string {
	n := len(pts)
	at := func(i int) pt { return pts[max(0, min(n-1, i))] }
	var b strings.Builder
	for i := 0; i < n-1; i++ {
		c1 := at(i).add(at(i + 1).sub(at(i - 1)).mul(1.0 / 6))
		c2 := at(i + 1).sub(at(i + 2).sub(at(i)).mul(1.0 / 6))
		b.WriteString("C" + c1.String() + " " + c2.String() + " " + at(i+1).String())
	}
	return b.String()
}

// polyline returns SVG path data for an open polyline.
func polyline(pts []pt) string {
	var b strings.Builder
	for i, p := range pts {
		if i == 0 {
			b.WriteString("M")
		} else {
			b.WriteString("L")
		}
		b.WriteString(p.String())
	}
	return b.String()
}
