# The banner

`banner.svg` heads the repository's README, `social.svg` is its social preview,
and `mark.svg` is the mark on its own. The Go program in this folder draws all
three, so don't edit them by hand: change the program, then run `make banner`
from the repository root. `make banner:check` fails when any of them is stale,
and CI runs it.

The program is a Go module of its own, so the server's `go.mod`, its build and
its tests don't see it. It draws with [Pinax](https://github.com/mab-go/pinax):
the sheet, its title block and lettering, and the harness behind `-out` and
`-check` are Pinax's, and the plat, its legend and the mark are this folder's.
`make banner:lint` lints it with the root `.golangci.yml`, and `make cyclo`
covers it with the rest of the repository.

## The drawing

The banner is a surveyor's plat of a mind map, drawn in plan, north up. The
root topic is the point of beginning, a brass survey disc with a cross stamped
in it. The topics are monuments, brass discs on traverse legs from it, and
their subtopics are pins on side shots, each lettered with its ID. A boundary
is a property line round a washed parcel, a relationship an easement, a summary
an overall dimension over the pins it spans, its value their range, and a
floating topic a monument off the traverse. The legend above the title block
gives each mark's name in a mind map.

Each leg is lettered with its call, its bearing and length, as a deed reads it
out: say the word. One monument is found, ringed by hand and marked FD, and a
new pin is set from it, its leg and its call in brass and marked SET. The rest
of the plat stands as it was: mind the map. A resurvey works the same way: it
finds the monuments before it sets new ones from them, and it never moves one
it found, as the server finds a topic before it edits by its ID, which never
changes.

The bearings and lengths are worked out from the drawing's own points. The
hand that marks FD and SET is Pinax's `hand`, seeded, so it marks them the same
way every run.

The title block gives the name, the motto, the file the server reads and
writes, the protocol it speaks, and the plat's datum, the root topic everything
is measured from.

## The mark

The mark is the plat in small: the point of beginning, with three legs to brass
monuments, a node and its branches. At 16 pixels it is a gold hub with three
spokes.

## Exact output

The program writes the same bytes on every CPU. Go may compile `x + y*z` as one
fused multiply-add on a CPU that has one, which rounds differently, so every
product or quotient that may reach a sum is rounded where it is computed,
`float64(y*z)`, and lengths are measured with `math.Sqrt`, never `math.Hypot`.
CI runs `make banner:check` on arm64 as well as on amd64 to hold the bytes
there.

## The social preview

GitHub takes the social preview as a PNG, under Settings, General, Social
preview. Render `social.svg` at 1280 by 640 in a browser and save that, for
instance with headless Chrome, run from this folder:

```bash
google-chrome --headless --hide-scrollbars --window-size=1280,640 \
    --screenshot=social.png "file://$PWD/social.svg"
```

## The fonts

The title block and labels are set in the faces Pinax embeds: Inter Display
SemiBold and Inter Regular, version 4.000, and JetBrains Mono Regular, version
2.304, all three under the SIL Open Font License 1.1, whose license files ship
with them in Pinax. Pinax draws the lettering as outlines, so the SVGs look the
same whatever fonts a viewer has. It reads the outlines with
`golang.org/x/image`, which this module needs only through Pinax.

The faces are cut down to printable ASCII. Lettering outside that range fails
`make banner` with the character it can't find.
