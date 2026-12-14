package main

import "github.com/mab-go/pinax/draw"

// The legend's box, in the plat's units: above the title block, right of the traverse.
const (
	legendLeft, legendTop, legendRight, legendBottom = 1170.0, 262.0, 1520.0, 436.0
	legendRow                                        = 28.0
)

// legendRows are the legend's rows: each survey mark, and its name in a mind map.
var legendRows = []struct {
	survey, mapped string
	symbol         func(d *draw.Drawing, at draw.Point)
}{
	{"MONUMENT", "topic", func(d *draw.Drawing, at draw.Point) {
		disc(d, at, 7, brass, draw.Ink, 1.6)
	}},
	{"PIN", "subtopic, its ID", func(d *draw.Drawing, at draw.Point) {
		disc(d, at, 4.5, draw.Paper, draw.Ink, draw.Thin)
	}},
	{"PROPERTY LINE", "boundary", func(d *draw.Drawing, at draw.Point) {
		d.Polyline(span(at), draw.Ink, draw.Thick, "12 3 3 3 3 3")
	}},
	{"EASEMENT", "relationship", func(d *draw.Drawing, at draw.Point) {
		ps := span(at)
		d.Polyline(ps, draw.Ink, draw.Thin, "5 3")
		arrowAt(d, ps, 0, 8, 5)
	}},
	{"OVERALL DIM.", "summary", func(d *draw.Drawing, at draw.Point) {
		ps := span(at)
		d.Line(ps[0], ps[2], draw.Ink, draw.Hair)
		d.Polygon(draw.Arrowhead(ps[0], ps[2], 7, 4), draw.Ink, "", 0, "")
		d.Polygon(draw.Arrowhead(ps[2], ps[0], 7, 4), draw.Ink, "", 0, "")
	}},
}

// span returns a short level line through at, as three points, for a legend symbol.
func span(at draw.Point) []draw.Point {
	return []draw.Point{{X: at.X - 18, Y: at.Y}, at, {X: at.X + 18, Y: at.Y}}
}

// legend draws the legend: a ruled box with a header, and a row for each mark.
func legend(c *canvas) {
	x0, y0, x1, y1 := legendLeft, legendTop, legendRight, legendBottom
	c.d.Polygon([]draw.Point{{X: x0, Y: y0}, {X: x1, Y: y0}, {X: x1, Y: y1}, {X: x0, Y: y1}}, "none", draw.Ink, draw.Thin, "")
	c.d.Line(draw.Point{X: x0, Y: y0 + 26}, draw.Point{X: x1, Y: y0 + 26}, draw.Ink, draw.Hair)
	c.text(c.faces.Mono, "LEGEND", 11, 2, draw.Point{X: x0 + 12, Y: y0 + 18}, 1, 0, 0, draw.Ink, false)
	c.text(c.faces.Mono, "IN THE MAP", 11, 2, draw.Point{X: x0 + 212, Y: y0 + 18}, 1, 0, 0, draw.Ink, true)
	for i, r := range legendRows {
		y := y0 + 52 + float64(float64(i)*legendRow)
		r.symbol(c.d, draw.Point{X: x0 + 30, Y: y - 4})
		c.mono(r.survey, 11.5, draw.Point{X: x0 + 62, Y: y}, 0, draw.Ink)
		c.text(c.faces.Mono, r.mapped, 11.5, 0, draw.Point{X: x0 + 212, Y: y}, 1, 0, 0, draw.Ink, true)
	}
}
