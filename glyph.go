package main

import (
	"fmt"
	"os"
	"strings"

	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
)

// Sturdy serif faces that suit a decorated initial, tried in order when no
// -font is given. The embedded Go Bold face is the last resort.
var fontCandidates = []string{
	"/System/Library/Fonts/Supplemental/Georgia.ttf",
	"/System/Library/Fonts/Supplemental/Times New Roman Bold.ttf",
	"/usr/share/fonts/truetype/dejavu/DejaVuSerif-Bold.ttf",
	"/usr/share/fonts/truetype/liberation/LiberationSerif-Bold.ttf",
	"/usr/share/fonts/TTF/DejaVuSerif-Bold.ttf",
	`C:\Windows\Fonts\georgia.ttf`,
	`C:\Windows\Fonts\timesbd.ttf`,
}

func parseFont(data []byte) (*sfnt.Font, error) {
	if c, err := sfnt.ParseCollection(data); err == nil && c.NumFonts() > 0 {
		return c.Font(0)
	}
	return sfnt.Parse(data)
}

func loadFont(path string) (*sfnt.Font, error) {
	if path != "" {
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		return parseFont(data)
	}
	for _, p := range fontCandidates {
		if data, err := os.ReadFile(p); err == nil {
			if f, err := parseFont(data); err == nil {
				return f, nil
			}
		}
	}
	return sfnt.Parse(gobold.TTF)
}

type segment struct {
	op  byte // 'M', 'L', 'Q' or 'C'
	pts [3]pt
}

// glyph is a letter outline already placed in canvas coordinates.
type glyph struct {
	segs     []segment
	contours [][]pt // flattened outline, one closed polygon per contour
}

// loadGlyph extracts the outline of r and fits it inside the rectangle
// (x0,y0)-(x1,y1), centred.
func loadGlyph(f *sfnt.Font, r rune, x0, y0, x1, y1 float64) (*glyph, error) {
	var buf sfnt.Buffer
	idx, err := f.GlyphIndex(&buf, r)
	if err != nil {
		return nil, err
	}
	if idx == 0 {
		return nil, fmt.Errorf("font has no glyph for %q", r)
	}
	raw, err := f.LoadGlyph(&buf, idx, fixed.I(1024), nil)
	if err != nil {
		return nil, err
	}
	if len(raw) == 0 {
		return nil, fmt.Errorf("glyph for %q is empty", r)
	}
	g := &glyph{}
	for _, s := range raw {
		seg := segment{}
		switch s.Op {
		case sfnt.SegmentOpMoveTo:
			seg.op = 'M'
		case sfnt.SegmentOpLineTo:
			seg.op = 'L'
		case sfnt.SegmentOpQuadTo:
			seg.op = 'Q'
		case sfnt.SegmentOpCubeTo:
			seg.op = 'C'
		}
		for i, a := range s.Args {
			seg.pts[i] = pt{float64(a.X) / 64, float64(a.Y) / 64}
		}
		g.segs = append(g.segs, seg)
	}

	// Fit to the target rectangle using the true outline bounds.
	g.flatten()
	bx0, by0, bx1, by1 := 1e9, 1e9, -1e9, -1e9
	for _, c := range g.contours {
		for _, p := range c {
			bx0, by0 = min(bx0, p.x), min(by0, p.y)
			bx1, by1 = max(bx1, p.x), max(by1, p.y)
		}
	}
	k := min((x1-x0)/(bx1-bx0), (y1-y0)/(by1-by0))
	ox := (x0+x1)/2 - k*(bx0+bx1)/2
	oy := (y0+y1)/2 - k*(by0+by1)/2
	for i := range g.segs {
		for j := range g.segs[i].pts {
			p := g.segs[i].pts[j]
			g.segs[i].pts[j] = pt{ox + k*p.x, oy + k*p.y}
		}
	}
	g.flatten()
	return g, nil
}

func argCount(op byte) int {
	switch op {
	case 'Q':
		return 2
	case 'C':
		return 3
	}
	return 1
}

func (g *glyph) flatten() {
	const steps = 14
	g.contours = nil
	var cur []pt
	var last pt
	for _, s := range g.segs {
		switch s.op {
		case 'M':
			if len(cur) > 2 {
				g.contours = append(g.contours, cur)
			}
			cur = []pt{s.pts[0]}
		case 'L':
			cur = append(cur, s.pts[0])
		case 'Q':
			for i := 1; i <= steps; i++ {
				t := float64(i) / steps
				u := 1 - t
				cur = append(cur, last.mul(u*u).add(s.pts[0].mul(2*u*t)).add(s.pts[1].mul(t*t)))
			}
		case 'C':
			for i := 1; i <= steps; i++ {
				t := float64(i) / steps
				u := 1 - t
				cur = append(cur, last.mul(u*u*u).add(s.pts[0].mul(3*u*u*t)).
					add(s.pts[1].mul(3*u*t*t)).add(s.pts[2].mul(t*t*t)))
			}
		}
		last = s.pts[argCount(s.op)-1]
	}
	if len(cur) > 2 {
		g.contours = append(g.contours, cur)
	}
}

// inside reports whether p is within the letter (non-zero winding rule).
func (g *glyph) inside(p pt) bool {
	wind := 0
	for _, c := range g.contours {
		n := len(c)
		for i := 0; i < n; i++ {
			a, b := c[i], c[(i+1)%n]
			cross := (b.x-a.x)*(p.y-a.y) - (p.x-a.x)*(b.y-a.y)
			if a.y <= p.y {
				if b.y > p.y && cross > 0 {
					wind++
				}
			} else if b.y <= p.y && cross < 0 {
				wind--
			}
		}
	}
	return wind != 0
}

// edge returns points spaced roughly step apart along the outline.
func (g *glyph) edge(step float64) []pt {
	var out []pt
	for _, c := range g.contours {
		n := len(c)
		for i := 0; i < n; i++ {
			a, b := c[i], c[(i+1)%n]
			k := int(a.dist(b)/step) + 1
			for j := 0; j < k; j++ {
				out = append(out, a.add(b.sub(a).mul(float64(j)/float64(k))))
			}
		}
	}
	return out
}

// path returns the outline as SVG path data.
func (g *glyph) path() string {
	var b strings.Builder
	for i, s := range g.segs {
		if s.op == 'M' && i > 0 {
			b.WriteString("Z")
		}
		b.WriteByte(s.op)
		for j := 0; j < argCount(s.op); j++ {
			if j > 0 {
				b.WriteByte(' ')
			}
			b.WriteString(s.pts[j].String())
		}
	}
	b.WriteString("Z")
	return b.String()
}
