// Command initial-letter draws decorated initials — a white letter on a
// black field filled with vine scrolls, in the manner of woodcut printers'
// initials — and writes them as SVG.
package main

import (
	"flag"
	"fmt"
	"html"
	"math/rand"
	"os"
	"strings"

	"golang.org/x/image/font/sfnt"
)

const (
	canvas = 800.0 // side of the viewBox
	inset  = 33.0  // width of the ruled frame around the field
)

func main() {
	letters := flag.String("letter", "O", "letter(s) to draw; one SVG is written per character")
	seed := flag.Int64("seed", 1, "random seed; each seed gives a different ornament")
	fontPath := flag.String("font", "", "TrueType/OpenType font for the letterform (default: a bold system serif)")
	out := flag.String("o", "%c.svg", "output file; %c is replaced by the letter")
	size := flag.Int("size", 800, "width and height of the SVG in pixels")
	ink := flag.String("ink", "#000", "colour of the field and outlines")
	paper := flag.String("paper", "#fff", "colour of the letter and ornament")
	flag.Parse()

	fnt, err := loadFont(*fontPath)
	if err != nil {
		fatal(err)
	}
	for _, r := range *letters {
		svg, err := draw(fnt, r, *seed, *size)
		if err != nil {
			fatal(err)
		}
		svg = strings.NewReplacer(`"#000"`, `"`+html.EscapeString(*ink)+`"`,
			`"#fff"`, `"`+html.EscapeString(*paper)+`"`).Replace(svg)
		name := strings.ReplaceAll(*out, "%c", string(r))
		if err := os.WriteFile(name, []byte(svg), 0o644); err != nil {
			fatal(err)
		}
		fmt.Println("wrote", name)
	}
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "initial-letter:", err)
	os.Exit(1)
}

// draw returns the SVG for one initial.
func draw(fnt *sfnt.Font, r rune, seed int64, size int) (string, error) {
	const side = canvas - 2*inset
	g, err := loadGlyph(fnt, r,
		inset+0.07*side, inset+0.07*side, canvas-inset-0.07*side, canvas-inset-0.07*side)
	if err != nil {
		return "", err
	}

	// Everything already on the field — the frame and the letter — is an
	// obstacle the ornament has to grow around.
	f := newField(inset, inset, side, 2.5)
	for i := range f.blocked {
		f.blocked[i] = g.inside(f.centre(i))
	}
	for d := 0.0; d <= side; d += 3 {
		f.add(pt{inset + d, inset}, 0)
		f.add(pt{inset + d, canvas - inset}, 0)
		f.add(pt{inset, inset + d}, 0)
		f.add(pt{canvas - inset, inset + d}, 0)
	}
	gr := &grower{f: f, rng: rand.New(rand.NewSource(seed*1000003 + int64(r))), letter: g}
	gr.letterLo = len(f.obs)
	for _, p := range g.edge(3) {
		f.add(p, 0)
	}
	gr.letterHi = len(f.obs)
	gr.grow()

	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %g %g">`+"\n",
		size, size, canvas, canvas)
	fmt.Fprintf(&b, "<title>Initial %s</title>\n", html.EscapeString(string(r)))
	fmt.Fprintf(&b, `<defs><path id="letter" d="%s"/>`, g.path())
	b.WriteString(`<clipPath id="inside"><use href="#letter"/></clipPath>`)
	fmt.Fprintf(&b, `<clipPath id="field"><rect x="%g" y="%g" width="%g" height="%g"/></clipPath></defs>`+"\n",
		inset, inset, side, side)

	// Ruled frame: alternating black and white bands, then the black field.
	for i, in := range []float64{0, 12, 24, 28, inset} {
		fmt.Fprintf(&b, `<rect x="%g" y="%g" width="%g" height="%g" fill="%s"/>`+"\n",
			in, in, canvas-2*in, canvas-2*in, []string{"#000", "#fff"}[i%2])
	}

	// Ornament, newest first, so each stem's root is tucked under the older
	// stem it branches from.
	b.WriteString(`<g clip-path="url(#field)" fill="#fff" stroke="#000" stroke-width="2" stroke-linejoin="round">` + "\n")
	for i := len(gr.groups) - 1; i >= 0; i-- {
		b.WriteString(strings.Join(gr.groups[i], ""))
		b.WriteString("\n")
	}
	b.WriteString("</g>\n")

	// The letter, with a black inline cut a little way inside its edge.
	b.WriteString(`<use href="#letter" fill="#fff" stroke="#000" stroke-width="5" stroke-linejoin="round"/>` + "\n")
	b.WriteString(`<g clip-path="url(#inside)" fill="none">` +
		`<use href="#letter" stroke="#000" stroke-width="19"/>` +
		`<use href="#letter" stroke="#fff" stroke-width="13"/></g>` + "\n")
	if len(gr.wraps) > 0 {
		// Stems that wrap round the front of the letter.
		b.WriteString(`<g fill="#fff" stroke="#000" stroke-width="2" stroke-linejoin="round">` + "\n")
		b.WriteString(strings.Join(gr.wraps, "\n"))
		b.WriteString("\n</g>\n")
	}
	b.WriteString("</svg>\n")
	return b.String(), nil
}
