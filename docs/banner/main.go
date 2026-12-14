// Command banner draws the xmind-mcp banner: a surveyor's plat of a mind map, its root
// topic the point of beginning, its topics monuments and pins joined by lettered
// calls, one monument found and a new pin set from it, on Pinax's sheet with a title
// block. Say the word. Mind the map.
//
// It writes banner.svg, for the top of the repository's README, social.svg, for its
// social preview, and mark.svg, the mark on its own, into the directory -out names.
// With -check it writes nothing, and fails if any file there differs from what it
// would write.
package main

import (
	"github.com/mab-go/pinax"
	"github.com/mab-go/pinax/lettering"
)

func main() {
	pinax.Main(
		pinax.File{Name: "banner.svg", Draw: func() ([]byte, error) { return sheet(1680, 720) }},
		pinax.File{Name: "social.svg", Draw: func() ([]byte, error) { return sheet(1280, 640) }},
		pinax.File{Name: "mark.svg", Draw: func() ([]byte, error) { return pinax.Mark("xmind-mcp", mark()), nil }},
	)
}

// block is what the title block says.
var block = pinax.TitleBlock{
	Name: "XMIND-MCP",
	Note: "Say the word. Mind the map.",
	Cells: [3]pinax.Cell{
		{Caption: "FILE", Value: ".xmind"},
		{Caption: "SPEAKS", Value: "MCP"},
		{Caption: "DATUM", Value: "the root topic"},
	},
}

// sheet returns the plat on a sheet w by h, as large as it goes.
func sheet(w, h float64) ([]byte, error) {
	faces, err := lettering.Standard()
	if err != nil {
		return nil, err
	}
	d, err := plat(faces)
	if err != nil {
		return nil, err
	}
	return pinax.Page{
		Width:  w,
		Height: h,
		Title: "xmind-mcp: Say the word. Mind the map. A surveyor's plat of a mind map: the" +
			" root topic a brass point of beginning, its topics monuments and pins joined by" +
			" lettered calls, one monument found and a new pin set from it.",
		Faces: faces,
		Body:  d.SVG(pinax.Fit(d, w, h)),
		Block: block,
	}.SVG()
}
