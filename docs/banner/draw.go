package main

import (
	"math"

	"github.com/mab-go/pinax/draw"
	"github.com/mab-go/pinax/lettering"
)

// Go may compile x + y*z as one fused multiply-add on a CPU that has one, which rounds
// differently, even when the product is in an earlier statement than the sum. So every
// product or quotient here that may reach a sum is rounded where it is computed,
// float64(y*z), and lengths are measured with math.Sqrt, never math.Hypot: the program
// writes the same bytes on every CPU.

// The plat's accent, and the dash of a property line, which Pinax doesn't have.
const (
	// brass is the brass of a survey disc, and the color of what was just set.
	brass = "#b5892e"
	// propertyLine is the dash of a boundary: long, short, short.
	propertyLine = "24 5 6 5 6 5"
)

// canvas is a drawing with the faces it is lettered in. It keeps the first error that
// lettering returns, so a scene can letter freely and check once.
type canvas struct {
	d     *draw.Drawing
	faces *lettering.Faces
	err   error
}

// text sets s in face at size, its baseline through at, turned so its baseline runs
// along the unit vector (cos, sin), and anchored there at its left (0), its middle
// (0.5), or its right (1).
func (c *canvas) text(face *lettering.Face, s string, size, tracking float64, at draw.Point, cos, sin, anchor float64, fill string, faint bool) {
	if c.err != nil {
		return
	}
	shape, err := lettering.Text{Face: face, S: s, Size: size, Tracking: tracking, Fill: fill, Faint: faint}.Shape()
	if err != nil {
		c.err = err
		return
	}
	w, err := face.Width(s, size, tracking)
	if err != nil {
		c.err = err
		return
	}
	shift := float64(-anchor * w)
	m := draw.Affine{A: cos, B: sin, C: -sin, D: cos,
		E: at.X + float64(cos*shift), F: at.Y + float64(sin*shift)}
	top := float64(-0.72 * size)
	c.d.Add(func(f draw.Frame) string { return shape.Path(m.Then(f)) },
		m.At(draw.Point{X: 0, Y: 0}), m.At(draw.Point{X: w, Y: 0}),
		m.At(draw.Point{X: 0, Y: top}), m.At(draw.Point{X: w, Y: top}))
}

// mono sets level lettering in the mono face.
func (c *canvas) mono(s string, size float64, at draw.Point, anchor float64, fill string) {
	c.text(c.faces.Mono, s, size, 0, at, 1, 0, anchor, fill, false)
}

// strokes draws each of a hand's strokes in ink at width.
func (c *canvas) strokes(ss [][]draw.Point, width float64) {
	for _, s := range ss {
		c.d.Polyline(s, draw.Ink, width, "")
	}
}

// disc draws the circle about at of radius r.
func disc(d *draw.Drawing, at draw.Point, r float64, fill, stroke string, width float64) {
	d.Polygon(draw.Circle(at, r, 48), fill, stroke, width, "")
}

// cubic returns n+1 points along the cubic Bezier curve a, b, c, e.
func cubic(a, b, c, e draw.Point, n int) []draw.Point {
	out := make([]draw.Point, n+1)
	for i := range out {
		t := float64(i) / float64(n)
		u := 1 - t
		w0, w1, w2, w3 := float64(u*u*u), float64(3*u*u*t), float64(3*u*t*t), float64(t*t*t)
		out[i] = draw.Point{
			X: float64(w0*a.X) + float64(w1*b.X) + float64(w2*c.X) + float64(w3*e.X),
			Y: float64(w0*a.Y) + float64(w1*b.Y) + float64(w2*c.Y) + float64(w3*e.Y),
		}
	}
	return out
}

// dist returns the distance from a to b.
func dist(a, b draw.Point) float64 {
	dx, dy := b.X-a.X, b.Y-a.Y
	return math.Sqrt(float64(dx*dx) + float64(dy*dy))
}

// lerp returns the point t of the way from a to b.
func lerp(a, b draw.Point, t float64) draw.Point {
	return draw.Point{X: a.X + float64((b.X-a.X)*t), Y: a.Y + float64((b.Y-a.Y)*t)}
}

// arrowAt draws a filled arrowhead at the end of the path ps, its tip back from the
// end by back, pointing along the path's last stretch.
func arrowAt(d *draw.Drawing, ps []draw.Point, back, length, width float64) {
	end, prev := ps[len(ps)-1], ps[len(ps)-3]
	tip := lerp(end, prev, back/dist(prev, end))
	d.Polygon(draw.Arrowhead(tip, prev, length, width), draw.Ink, "", 0, "")
}

// dimension draws an overall dimension from a to b, both on one level line: arrowheads
// at both ends, and value set above its middle.
func (c *canvas) dimension(a, b draw.Point, value string) {
	c.d.Line(a, b, draw.Ink, draw.Hair)
	c.d.Polygon(draw.Arrowhead(a, b, 11, 5), draw.Ink, "", 0, "")
	c.d.Polygon(draw.Arrowhead(b, a, 11, 5), draw.Ink, "", 0, "")
	c.mono(value, 12, draw.Point{X: float64((a.X + b.X) / 2), Y: a.Y - 5}, 0.5, draw.Ink)
}
