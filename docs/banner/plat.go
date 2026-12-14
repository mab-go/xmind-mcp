package main

import (
	"fmt"
	"math"

	"github.com/mab-go/pinax/draw"
	"github.com/mab-go/pinax/hand"
	"github.com/mab-go/pinax/lettering"
)

// The plat, in its own units, y down. Its root topic is the point of beginning; its
// topics are monuments on traverse legs from it; their subtopics are pins on side shots,
// each lettered with its ID.
var (
	beginning = draw.Point{X: 560, Y: 320}
	monuments = []draw.Point{{X: 300, Y: 150}, {X: 850, Y: 140}, {X: 900, Y: 400}, {X: 330, Y: 500}}
	pins      = [][]pin{
		{{draw.Point{X: 130, Y: 80}, "9a1e"}, {draw.Point{X: 120, Y: 235}, "c204"}, {draw.Point{X: 300, Y: 32}, "5f3b"}},
		{{draw.Point{X: 1000, Y: 50}, "e7d2"}, {draw.Point{X: 1060, Y: 150}, "2b6c"}, {draw.Point{X: 990, Y: 250}, "8f10"}},
		{{draw.Point{X: 1060, Y: 330}, "41ac"}, {draw.Point{X: 1040, Y: 450}, "d93e"}},
		{{draw.Point{X: 170, Y: 560}, "7c55"}, {draw.Point{X: 330, Y: 600}, "0e8b"}, {draw.Point{X: 480, Y: 590}, "b6f4"}},
	}

	// found is the monument found, and set the pin set from it.
	found = 2
	set   = pin{draw.Point{X: 990, Y: 528}, "a0f7"}

	// parcel is the boundary round the second monument's pins.
	parcel = []draw.Point{{X: 952, Y: 14}, {X: 1098, Y: 22}, {X: 1110, Y: 186}, {X: 1036, Y: 292}, {X: 942, Y: 270}}

	// floating is a floating topic: a monument off the traverse, tied to nothing.
	floating = pin{draw.Point{X: 720, Y: 574}, "3d9a"}
)

// pin is a point on the plat and the ID lettered beside it.
type pin struct {
	at draw.Point
	id string
}

// The seed of the hand that marks the found monument and the set pin, so that it marks
// them the same way every run.
const fieldSeed = 0x7a3c19e5

// plat draws the plat: a surveyor's plat of a mind map. A boundary is a property line
// round a parcel, a relationship an easement, a summary an overall dimension over the
// pins it spans, and a floating topic a monument off the traverse. Each leg is lettered
// with its call, its bearing and length, as a deed reads it out; the found monument is
// ringed by hand and marked FD, and the leg to the pin set from it, and its call, are
// in brass. A legend above the title block gives each mark's name in a mind map.
func plat(faces *lettering.Faces) (*draw.Drawing, error) {
	var d draw.Drawing
	c := &canvas{d: &d, faces: faces}

	d.Polygon(parcel, brass, "", 0, ` fill-opacity="0.22"`)
	d.Polygon(parcel, "none", draw.Ink, draw.Thick, ` stroke-dasharray="`+propertyLine+`"`)
	easement := cubic(pins[0][2].at, draw.Point{X: 470, Y: -70}, draw.Point{X: 840, Y: -70}, pins[1][0].at, 60)
	d.Polyline(easement, draw.Ink, draw.Thin, draw.Hidden)
	arrowAt(&d, easement, 8, 13, 8)

	traverse(c)
	summary(c, pins[3])
	for _, ps := range pins {
		for _, p := range ps {
			disc(&d, p.at, 5, draw.Paper, draw.Ink, draw.Thin)
			c.mono(p.id, 11, draw.Point{X: p.at.X + 9, Y: p.at.Y + 4}, 0, draw.Ink)
		}
	}
	monument(c, floating)
	for _, m := range monuments {
		disc(&d, m, 11, brass, draw.Ink, draw.Thick)
	}
	pointOfBeginning(c)
	if err := findAndSet(c); err != nil {
		return nil, err
	}
	northArrow(c)
	legend(c)
	return &d, c.err
}

// traverse draws the side shots to the pins, then the legs from the point of beginning
// to the monuments, each with its call.
func traverse(c *canvas) {
	for i, ps := range pins {
		for _, p := range ps {
			c.d.Line(monuments[i], p.at, draw.Ink, draw.Thin)
		}
	}
	for _, m := range monuments {
		c.d.Line(beginning, m, draw.Ink, draw.Thick)
		c.call(beginning, m, draw.Ink)
	}
}

// call letters the leg from a to b with its bearing and length, along it, above it, and
// reading left to right.
func (c *canvas) call(a, b draw.Point, fill string) {
	l := dist(a, b)
	cos, sin := (b.X-a.X)/l, (b.Y-a.Y)/l
	if cos < 0 {
		cos, sin = -cos, -sin
	}
	mid := lerp(a, b, 0.5)
	at := draw.Point{X: mid.X + float64(6*sin), Y: mid.Y - float64(6*cos)}
	s := fmt.Sprintf("%s  %.2f", bearing(a, b), float64(l*0.5))
	c.text(c.faces.Mono, s, 11.5, 0, at, cos, sin, 0.5, fill, false)
}

// bearing returns the bearing from a to b as a surveyor writes it, from north or south
// toward east or west in degrees and minutes: N 47-12 E. North is up, and y runs down.
func bearing(a, b draw.Point) string {
	east, north := b.X-a.X, a.Y-b.Y
	ns, ew := "N", "E"
	if north < 0 {
		ns = "S"
	}
	if east < 0 {
		ew = "W"
	}
	angle := float64(math.Atan2(math.Abs(east), math.Abs(north)) * 180 / math.Pi)
	deg := math.Floor(angle)
	mins := math.Round(float64((angle - deg) * 60))
	if mins == 60 {
		deg, mins = deg+1, 0
	}
	return fmt.Sprintf("%s %02.0f-%02.0f %s", ns, deg, mins, ew)
}

// summary draws a summary as an overall dimension under the pins it spans, its value
// the range of the pins in their parent's children.
func summary(c *canvas, ps []pin) {
	const y = 640.0
	first, last := ps[0].at, ps[len(ps)-1].at
	for _, p := range []draw.Point{first, last} {
		c.d.Line(draw.Point{X: p.X, Y: p.Y + 9}, draw.Point{X: p.X, Y: y + 8}, draw.Ink, draw.Hair)
	}
	c.dimension(draw.Point{X: first.X, Y: y}, draw.Point{X: last.X, Y: y}, fmt.Sprintf("(0,%d)", len(ps)-1))
}

// monument draws a concrete monument, a square with a dot, and its ID.
func monument(c *canvas, p pin) {
	at := p.at
	c.d.Polygon([]draw.Point{{X: at.X - 8, Y: at.Y - 8}, {X: at.X + 8, Y: at.Y - 8}, {X: at.X + 8, Y: at.Y + 8}, {X: at.X - 8, Y: at.Y + 8}},
		draw.Paper, draw.Ink, draw.Thin, "")
	disc(c.d, at, 2, draw.Ink, "", 0)
	c.mono(p.id, 11, draw.Point{X: at.X + 13, Y: at.Y + 4}, 0, draw.Ink)
}

// pointOfBeginning draws the point of beginning: a brass disc, ringed, a cross stamped
// in it, and its label.
func pointOfBeginning(c *canvas) {
	b := beginning
	disc(c.d, b, 22, brass, draw.Ink, draw.Thick)
	disc(c.d, b, 15, "none", draw.Ink, draw.Hair)
	c.d.Line(draw.Point{X: b.X - 9, Y: b.Y}, draw.Point{X: b.X + 9, Y: b.Y}, draw.Ink, draw.Thin)
	c.d.Line(draw.Point{X: b.X, Y: b.Y - 9}, draw.Point{X: b.X, Y: b.Y + 9}, draw.Ink, draw.Thin)
	c.mono("P.O.B.", 13, draw.Point{X: b.X + 28, Y: b.Y + 34}, 0, draw.Ink)
}

// findAndSet marks the found monument, ringed by hand and marked FD, and draws the leg
// to the pin set from it, its call, and the pin, in brass, marked SET.
func findAndSet(c *canvas) error {
	h := hand.New(fieldSeed)
	m := monuments[found]
	c.d.Polyline(h.Circle(m, 25), draw.Ink, 1.5, "")
	fd, err := h.Word("FD", m.X-74, m.Y+44, 19)
	if err != nil {
		return err
	}
	c.strokes(fd, 1.6)
	c.d.Line(m, set.at, brass, 3.2)
	c.call(m, set.at, brass)
	disc(c.d, set.at, 6, draw.Paper, brass, 2)
	c.mono(set.id, 11, draw.Point{X: set.at.X + 10, Y: set.at.Y + 4}, 0, brass)
	sw, err := h.Word("SET", set.at.X-70, set.at.Y+16, 19)
	if err != nil {
		return err
	}
	c.strokes(sw, 1.6)
	return nil
}

// northArrow draws the north arrow at the plat's upper left.
func northArrow(c *canvas) {
	c.d.Line(draw.Point{X: 40, Y: 116}, draw.Point{X: 40, Y: 36}, draw.Ink, draw.Thin)
	c.d.Polygon([]draw.Point{{X: 40, Y: 22}, {X: 31, Y: 64}, {X: 40, Y: 56}}, draw.Ink, draw.Ink, draw.Thin, "")
	c.d.Polygon([]draw.Point{{X: 40, Y: 22}, {X: 40, Y: 56}, {X: 49, Y: 64}}, draw.Paper, draw.Ink, draw.Thin, "")
	c.text(c.faces.Title, "N", 20, 0, draw.Point{X: 40, Y: 14}, 1, 0, 0.5, draw.Ink, false)
}
