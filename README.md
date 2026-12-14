# initial-letter

Draws decorated initials as SVG: a letter on a dark field filled with vine
scrolls, leaves, flowers and berries, in the manner of woodcut printers'
initials such as Frederic Goudy's Cloister Initials.

<img src="O.svg" width="320" alt="A decorated initial O">

The ornament is generated, not traced, so every letter and every seed gives a
different design.

## Usage

Requires Go 1.26 or later.

```sh
go run . -letter O                  # writes O.svg
go run . -letter ABC -seed 7        # A.svg, B.svg and C.svg, with a different ornament
go run . -letter I -font fonts/GoudyBookletter1911.ttf \
    -ink "#1B1E21" -paper "#BDBDBD" -o initial.svg
```

| Flag | Default | Meaning |
|---|---|---|
| `-letter` | `O` | Character(s) to draw. One SVG is written per character. |
| `-seed` | `1` | Random seed. Each seed gives a different ornament for the same letter. |
| `-font` | a system serif | TrueType or OpenType font (`.ttf`, `.otf`, `.ttc`) to take the letterform from. |
| `-o` | `%c.svg` | Output file. `%c` is replaced by the letter. |
| `-size` | `800` | Width and height of the SVG in pixels. |
| `-ink` | `#000` | Colour of the field and outlines. |
| `-paper` | `#fff` | Colour of the letter and ornament. |

Without `-font`, the program looks for Georgia or Times New Roman Bold (macOS,
Windows) or DejaVu Serif Bold or Liberation Serif Bold (Linux), and falls back
to the embedded Go Bold face.

## Choosing a font

The letter has to hold its own against a busy background, so sturdy faces work
best. Thin faces still render, but the letter recedes into the vines and the
black inline only appears where a stroke is wide enough to carry it. Narrow
letters such as "I" are the hardest case.

Two fonts from Google Fonts (both under the SIL Open Font License) are included
in `fonts/`: Aboreto and Goudy Bookletter 1911.

## How it works

1. **Letter.** The glyph outline is read from the font and scaled to fit the
   field (`glyph.go`).
2. **Clearance field.** A grid over the field records the distance from each
   cell to the nearest thing already drawn, starting with the frame and the
   letter (`field.go`).
3. **Growth.** The program repeatedly takes the largest empty circle left on
   the field and fills it (`ornament.go`):
   - a large circle gets a spiral stem with serrated leaves and a tulip or
     rosette at its tip;
   - a small one gets a single leaflet;
   - a tiny one gets a berry.

   The largest empty circle always touches something already drawn, so each
   new stem starts tangent to an older stem, the letter or the frame, and
   appears to branch from it.
4. **Wraps.** Up to five stems that sprout from the letter are extended back
   across its stroke and clipped to the letter, so they seem to come round
   from behind it.
5. **Output.** Shapes are written in the paper colour with ink outlines,
   newest first, so each stem's root is hidden under the one it grew from
   (`main.go`).

## Limitations

- Files are around 400 KB each. Running them through
  [SVGO](https://github.com/svg/svgo) should reduce that.
- The fill is more even and mechanical than a hand-drawn initial.
- Variable fonts are read at their default instance only.
