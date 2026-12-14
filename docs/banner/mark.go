package main

import (
	"strings"

	"github.com/mab-go/pinax/draw"
)

// mark is the plat in small, on the mark's tile, MarkTile across: the point of
// beginning, a brass disc with its cross stamped in it, and three legs to brass
// monuments, a node and its branches. At 16 pixels it is a gold hub with three spokes.
func mark() string {
	id := draw.Frame{S: 1}
	var b strings.Builder
	add := func(s string) { b.WriteString(s + "\n") }

	c := draw.Point{X: 54, Y: 62}
	ends := []draw.Point{{X: 100, Y: 22}, {X: 102, Y: 96}, {X: 16, Y: 100}}
	for _, e := range ends {
		add(draw.Polyline([]draw.Point{c, e}, id, draw.Ink, 5, ""))
	}
	for _, e := range ends {
		add(draw.Polygon(draw.Circle(e, 11, 64), id, brass, draw.Ink, 2.8, ""))
	}

	const r, k = 25.0, 10.5
	add(draw.Polygon(draw.Circle(c, r, 64), id, brass, draw.Ink, 3.2, ""))
	add(draw.Polygon(draw.Circle(c, float64(r*0.7), 64), id, "none", draw.Ink, 1.3, ""))
	add(draw.Polyline([]draw.Point{{X: c.X - k, Y: c.Y}, {X: c.X + k, Y: c.Y}}, id, draw.Ink, 2.6, ""))
	add(draw.Polyline([]draw.Point{{X: c.X, Y: c.Y - k}, {X: c.X, Y: c.Y + k}}, id, draw.Ink, 2.6, ""))
	return b.String()
}
