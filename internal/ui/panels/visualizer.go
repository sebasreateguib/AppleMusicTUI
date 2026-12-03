package panels

import (
	"math"
	"strconv"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/sebasreateguib/applemusictui/internal/ui/theme"
)

type VisualizerStyle string

const (
	VisualizerCava     VisualizerStyle = "Cava"
	VisualizerBarGraph VisualizerStyle = "BarGraph"
	VisualizerHeadUnit VisualizerStyle = "HeadUnit"
	VisualizerAnalogVU VisualizerStyle = "AnalogVu"
	VisualizerWinamp   VisualizerStyle = "Winamp"
	VisualizerOutrun   VisualizerStyle = "Outrun"
	VisualizerRackEQ   VisualizerStyle = "RackEq"
)

var visualizerStyles = []VisualizerStyle{
	VisualizerCava,
	VisualizerBarGraph,
	VisualizerHeadUnit,
	VisualizerAnalogVU,
	VisualizerWinamp,
	VisualizerOutrun,
	VisualizerRackEQ,
}

func IsVisualizerStyle(style string) bool {
	for _, candidate := range visualizerStyles {
		if string(candidate) == style {
			return true
		}
	}
	return false
}

func NextVisualizerStyle(style string) VisualizerStyle {
	for i, candidate := range visualizerStyles {
		if string(candidate) == style {
			return visualizerStyles[(i+1)%len(visualizerStyles)]
		}
	}
	return visualizerStyles[1]
}

var eighthBlocks = []rune(" ▁▂▃▄▅▆▇█")

// renderVisualizer draws one column per bar level (0-255), growing from the
// bottom, with a blank column between bars.
func renderVisualizer(levels []byte, width int, height int) string {
	if height <= 0 || width <= 0 {
		return ""
	}
	style := lipgloss.NewStyle().Foreground(lipgloss.Color("#FA243C"))
	bars := (width + 1) / 2

	rows := make([]string, height)
	for y := range rows {
		row := []rune(strings.Repeat(" ", width))
		base := (height - 1 - y) * 8
		for i := 0; i < bars && len(levels) > 0; i++ {
			// Spread levels over the columns: the counts only differ while
			// cava restarts after a resize, or on extremely wide terminals.
			h := int(levels[i*len(levels)/bars]) * height * 8 / 255
			row[i*2] = eighthBlocks[max(0, min(8, h-base))]
		}
		rows[y] = style.Render(string(row))
	}
	return strings.Join(rows, "\n")
}

// vcell is one terminal cell of a canvas: a rune and its foreground colour
// ("" leaves the terminal default).
type vcell struct {
	r rune
	c string
}

// vcanvas is a small grid the styles draw on, so each one can compose its own
// shapes instead of sharing one bar renderer.
type vcanvas struct {
	w, h  int
	cells [][]vcell
}

func newCanvas(w, h int) *vcanvas {
	cv := &vcanvas{w: w, h: h, cells: make([][]vcell, h)}
	for y := range cv.cells {
		cv.cells[y] = make([]vcell, w)
		for x := range cv.cells[y] {
			cv.cells[y][x] = vcell{r: ' '}
		}
	}
	return cv
}

func (cv *vcanvas) set(x, y int, r rune, color string) {
	if x < 0 || y < 0 || x >= cv.w || y >= cv.h {
		return
	}
	cv.cells[y][x] = vcell{r: r, c: color}
}

func (cv *vcanvas) text(x, y int, s string, color string) {
	for _, r := range s {
		cv.set(x, y, r, color)
		x++
	}
}

func (cv *vcanvas) String() string {
	rows := make([]string, cv.h)
	for y, row := range cv.cells {
		var sb strings.Builder
		for x := 0; x < len(row); {
			end := x
			run := make([]rune, 0, len(row)-x)
			for end < len(row) && row[end].c == row[x].c {
				run = append(run, row[end].r)
				end++
			}
			if row[x].c == "" {
				sb.WriteString(string(run))
			} else {
				sb.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color(row[x].c)).Render(string(run)))
			}
			x = end
		}
		rows[y] = sb.String()
	}
	return strings.Join(rows, "\n")
}

func clampInt(v, lo, hi int) int { return max(lo, min(v, hi)) }

// levelAt picks the level of bar i out of n, spreading the levels evenly.
func levelAt(levels []byte, i, n int) int {
	if len(levels) == 0 || n <= 0 {
		return 0
	}
	return int(levels[clampInt(i*len(levels)/n, 0, len(levels)-1)])
}

// groupLevel is the loudest level among the bars that fall into group i of n.
func groupLevel(levels []byte, i, n int) int {
	if len(levels) == 0 || n <= 0 {
		return 0
	}
	lo := clampInt(i*len(levels)/n, 0, len(levels)-1)
	hi := clampInt((i+1)*len(levels)/n, lo+1, len(levels))
	peak := 0
	for _, l := range levels[lo:hi] {
		peak = max(peak, int(l))
	}
	return peak
}

// smoothAt interpolates between neighbouring levels so a silhouette across
// w columns has no steps.
func smoothAt(levels []byte, x, w int) int {
	switch len(levels) {
	case 0:
		return 0
	case 1:
		return int(levels[0])
	}
	pos := float64(x) * float64(len(levels)-1) / float64(max(1, w-1))
	lo := clampInt(int(pos), 0, len(levels)-1)
	hi := min(lo+1, len(levels)-1)
	f := pos - float64(lo)
	return int(float64(levels[lo])*(1-f) + float64(levels[hi])*f + 0.5)
}

// meanLevel is the average level of levels[from:to].
func meanLevel(levels []byte, from, to int) int {
	from, to = clampInt(from, 0, len(levels)), clampInt(to, 0, len(levels))
	if to <= from {
		return 0
	}
	sum := 0
	for _, l := range levels[from:to] {
		sum += int(l)
	}
	return sum / (to - from)
}

// ramp picks from a palette ordered bottom to top, where y is a row counted
// from the top of a drawing height rows tall.
func ramp(palette []string, y, height int) string {
	fromBottom := height - 1 - y
	return palette[clampInt(fromBottom*len(palette)/max(1, height), 0, len(palette)-1)]
}

// drawBars draws vertical bars with eighth-block precision into the region
// (x0, y0, w, h), centred, and returns how many it drew.
func drawBars(cv *vcanvas, x0, y0, w, h int, levels []byte, barW, gap int, colorOf func(i, y, level int) string) int {
	n := (w + gap) / (barW + gap)
	if n <= 0 || h <= 0 {
		return 0
	}
	off := (w - (n*(barW+gap) - gap)) / 2
	for i := range n {
		level := levelAt(levels, i, n)
		units := level * h * 8 / 255
		for y := range h {
			blk := eighthBlocks[clampInt(units-(h-1-y)*8, 0, 8)]
			if blk == ' ' {
				continue
			}
			for k := range barW {
				cv.set(x0+off+i*(barW+gap)+k, y0+y, blk, colorOf(i, y, level))
			}
		}
	}
	return n
}

// freqLabel names the frequency at the centre of bar i of n, assuming cava's
// default log-spaced range of 50 Hz to 10 kHz.
func freqLabel(i, n int) string {
	hz := 50 * math.Pow(200, (float64(i)+0.5)/float64(n))
	if hz < 1000 {
		return strconv.Itoa(int(hz/5+0.5) * 5)
	}
	k := strconv.FormatFloat(hz/1000, 'f', 1, 64)
	return strings.TrimSuffix(k, ".0") + "k"
}

// renderBarGraph draws a bar chart: wide bars coloured by how loud they are (a
// sunset from violet through pink to the app's red accent and orange peaks),
// with the frequency of each underneath.
func renderBarGraph(levels []byte, width, height int) string {
	stops := []string{"#7B5BE6", "#D6409F", string(theme.Accent), "#FF9A3D"}
	cv := newCanvas(width, height)
	const barW, gap = 4, 1
	n := (width + gap) / (barW + gap)
	if n < 1 || height < 3 {
		// No room for labels: plain bars.
		drawBars(cv, 0, 0, width, height, levels, 3, 1, func(_, _, level int) string {
			return gradient(stops, float64(level)/255)
		})
		return cv.String()
	}
	off := (width - (n*(barW+gap) - gap)) / 2
	barsH := height - 1 // the last row is for the frequencies
	for i := range n {
		level := groupLevel(levels, i, n)
		color := gradient(stops, float64(level)/255)
		x0 := off + i*(barW+gap)
		units := level * barsH * 8 / 255
		for y := range barsH {
			blk := eighthBlocks[clampInt(units-(barsH-1-y)*8, 0, 8)]
			for k := range barW {
				cv.set(x0+k, y, blk, color)
			}
		}
		freq := freqLabel(i, n)
		cv.text(x0+(barW-len(freq))/2, height-1, freq, "#7D838B")
	}
	return cv.String()
}

// renderHeadUnit draws a car-stereo spectrum: a dense smooth skyline mirrored
// around a centre line, under a station header.
func renderHeadUnit(levels []byte, width, height int) string {
	cv := newCanvas(width, height)
	green := "#56F08A"
	cv.text(max(0, (width-len("FM 98.5 ▪ SPECTRUM ▪ AUTO"))/2), 0, "FM 98.5 ▪ SPECTRUM ▪ AUTO", green)
	body := height - 1
	if body <= 0 {
		return cv.String()
	}
	palette := []string{"#56F08A", "#C7F464", "#F4D35E"}
	half := body / 2
	axis := 1 + half // first row below the upper half
	if half == 0 {
		// A single row cannot mirror: draw plain smooth columns.
		for x := range width {
			cv.set(x, 1, eighthBlocks[clampInt(smoothAt(levels, x, width)*8/255, 0, 8)], green)
		}
		return cv.String()
	}
	if body%2 == 1 {
		for x := range width {
			cv.set(x, axis, '─', "#2F5D41")
		}
		axis++
	}
	for x := range width {
		units := smoothAt(levels, x, width) * half * 8 / 255
		for k := range half {
			color := palette[clampInt(k*len(palette)/half, 0, len(palette)-1)]
			rest := units - k*8
			if blk := eighthBlocks[clampInt(rest, 0, 8)]; blk != ' ' {
				cv.set(x, 1+half-1-k, blk, color) // grows up from the axis
			}
			switch {
			case rest >= 8:
				cv.set(x, axis+k, '█', color) // and down
			case rest >= 4:
				cv.set(x, axis+k, '▀', color)
			case rest >= 1:
				cv.set(x, axis+k, '▔', color)
			}
		}
	}
	return cv.String()
}

// renderAnalogVU draws two needle meters (low and high bands as L and R) over
// a dB scale, with a red zone at the top of the range.
func renderAnalogVU(levels []byte, width, height int) string {
	cv := newCanvas(width, height)
	const trackX = 3
	trackW := width - trackX - 1
	if trackW < 8 {
		return cv.String()
	}
	amber, dim, red, redDim := "#F6C453", "#3F3F46", "#F04438", "#7F1D1D"
	zone := trackW * 3 / 4

	// Scale ruler across the top.
	for i := range trackW {
		ch, color := '─', "#A1A1AA"
		if i%(max(2, trackW/8)) == 0 {
			ch = '┬'
		}
		if i >= zone {
			color = red
		}
		cv.set(trackX+i, 0, ch, color)
	}

	avail := height - 2
	channels := []struct {
		name  string
		level int
	}{
		{"L", meanLevel(levels, 0, (len(levels)+1)/2)},
		{"R", meanLevel(levels, len(levels)/2, len(levels))},
	}
	rows := max(1, avail/2)
	if avail < 2 {
		channels = channels[:1]
	}
	y := 1
	for c, ch := range channels {
		needle := clampInt(min(255, ch.level*3/2)*(trackW-1)/255, 0, trackW-1)
		for r := range rows {
			if y >= height-1 {
				break
			}
			if r == rows/2 {
				cv.text(0, y, ch.name, amber)
			}
			for i := range trackW {
				switch {
				case i == needle:
					cv.set(trackX+i, y, '┃', amber)
				case i >= zone:
					cv.set(trackX+i, y, '·', redDim)
				default:
					cv.set(trackX+i, y, '·', dim)
				}
			}
			y++
		}
		if c == 0 && avail-2*rows > 0 {
			y++ // spare row between the meters
		}
	}

	// dB legend along the bottom.
	marks := []struct {
		frac  float64
		label string
	}{{0, "-20"}, {0.3, "-10"}, {0.5, "-7"}, {0.65, "-5"}, {0.8, "-3"}, {0.92, "0"}, {1, "+3"}}
	if trackW < 40 {
		marks = []struct {
			frac  float64
			label string
		}{{0, "-20"}, {0.5, "-7"}, {0.92, "0"}}
	}
	next := trackX
	for _, m := range marks {
		x := clampInt(trackX+int(m.frac*float64(trackW-1))-len(m.label)/2, trackX, width-len(m.label))
		if x < next {
			continue
		}
		color := "#71717A"
		if m.frac >= 0.75 {
			color = red
		}
		cv.text(x, height-1, m.label, color)
		next = x + len(m.label) + 1
	}
	return cv.String()
}

// renderWinamp draws the classic pixel spectrum: narrow bars made of whole
// cells, green to red from the bottom, each topped by a floating cap.
func renderWinamp(levels []byte, width, height int) string {
	palette := []string{"#38E25D", "#B6E43A", "#F8E83C", "#F04438"}
	cv := newCanvas(width, height)
	const barW, gap = 2, 1
	n := (width + gap) / (barW + gap)
	off := (width - (n*(barW+gap) - gap)) / 2
	for i := range n {
		lit := (levelAt(levels, i, n)*height + 254) / 255
		for r := range lit {
			y := height - 1 - r
			for k := range barW {
				cv.set(off+i*(barW+gap)+k, y, '█', ramp(palette, y, height))
			}
		}
		if lit == 0 {
			continue
		}
		capY, capCh := height-1-lit, '▔'
		if capY < 0 {
			capY, capCh = 0, '▀'
		}
		for k := range barW {
			cv.set(off+i*(barW+gap)+k, capY, capCh, "#E5E7EB")
		}
	}
	return cv.String()
}

// setDot lights one braille dot, in a grid of 2x4 dots per cell. It leaves
// cells that already hold something else alone.
func (cv *vcanvas) setDot(px, py int, color string) {
	x, y := px/2, py/4
	if px < 0 || py < 0 || x >= cv.w || y >= cv.h {
		return
	}
	cur := cv.cells[y][x].r
	if cur != ' ' && (cur < 0x2800 || cur > 0x28FF) {
		return
	}
	if cur == ' ' {
		cur = 0x2800
	}
	bit := [4][2]rune{{0x01, 0x08}, {0x02, 0x10}, {0x04, 0x20}, {0x40, 0x80}}[py%4][px%2]
	cv.cells[y][x] = vcell{r: cur | bit, c: color}
}

// dotLine draws a straight line between two dot positions.
func (cv *vcanvas) dotLine(x0, y0, x1, y1 int, color string) {
	dx, dy := x1-x0, y1-y0
	steps := max(abs(dx), abs(dy))
	if steps == 0 {
		cv.setDot(x0, y0, color)
		return
	}
	for i := 0; i <= steps; i++ {
		cv.setDot(x0+dx*i/steps, y0+dy*i/steps, color)
	}
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// gradient blends between hex colours: f=0 gives stops[0], f=1 the last.
func gradient(stops []string, f float64) string {
	f = max(0, min(1, f)) * float64(len(stops)-1)
	i := min(int(f), len(stops)-2)
	t := f - float64(i)
	channel := func(c string, shift int) float64 {
		var v int
		for _, d := range c[1+shift : 3+shift] {
			v = v*16 + strings.IndexRune("0123456789abcdef", d|0x20)
		}
		return float64(v)
	}
	out := []byte{'#'}
	for _, shift := range []int{0, 2, 4} {
		v := int(channel(stops[i], shift)*(1-t) + channel(stops[i+1], shift)*t + 0.5)
		out = append(out, "0123456789ABCDEF"[v/16], "0123456789ABCDEF"[v%16])
	}
	return string(out)
}

// renderOutrun draws a retro sunset: a round striped sun sinking behind a
// smooth neon skyline, over a horizon and a perspective grid. The sun and the
// grid are drawn in braille dots, so the circle and the diagonals are smooth.
func renderOutrun(levels []byte, width, height int) string {
	cv := newCanvas(width, height)
	ground := clampInt(height*2/5, 2, max(2, height-2))
	sky := height - ground
	horizon := sky
	dotsW, dotsH := width*2, height*4
	horizonDot := horizon * 4 // the first dot row below the sky

	// Sun: a half disc sitting on the horizon. A dot is square, so the radius
	// is the same in both directions.
	r := min(sky*4, width)
	sunColors := []string{"#FF4FD8", "#FF7A5C", "#FFB347", "#FFE066"}
	for py := horizonDot - r; py < horizonDot; py++ {
		d := float64(horizonDot - py) // dots above the horizon
		if r >= 12 {
			// Stripes cut into the lower part, thicker towards the horizon.
			t := d / float64(r)
			period := max(3, r/5)
			if t < 0.55 && int(d)%period < int((0.55-t)/0.55*float64(period-1)+0.5) {
				continue
			}
		}
		cellCenter := float64(horizonDot - (py/4*4 + 2))
		color := gradient(sunColors, cellCenter/float64(r))
		half := int(math.Sqrt(float64(r*r) - (d-0.5)*(d-0.5)))
		for px := dotsW/2 - half; px < dotsW/2+half; px++ {
			cv.setDot(px, py, color)
		}
	}

	// Perspective grid: lines converge on the middle of the horizon.
	gridColor := "#8A4BD8"
	vx, vy := dotsW/2, horizonDot+2
	depth := dotsH - 1 - vy
	// Few lines: on a shallow floor more of them just merge into a solid band.
	spacing := max(depth*3/2, dotsW/14)
	for j := -4; j <= 4; j++ {
		cv.dotLine(vx, vy, vx+j*spacing, dotsH-1, gridColor)
	}
	last := -1
	for k := 1; k <= ground; k++ {
		t := float64(k) / float64(ground)
		py := vy + int(float64(depth)*t*t)
		if py == last {
			continue
		}
		last = py
		for px := 0; px < dotsW; px++ {
			cv.setDot(px, py, gridColor)
		}
	}

	// Skyline, in front of the sun.
	city := []string{"#13D8FF", "#4778FF", "#B34DFF", "#FF4FD8"}
	for x := range width {
		units := smoothAt(levels, x, width) * sky * 8 / 255
		for y := range sky {
			if blk := eighthBlocks[clampInt(units-(sky-1-y)*8, 0, 8)]; blk != ' ' {
				cv.set(x, y, blk, ramp(city, y, sky))
			}
		}
	}
	for x := range width {
		cv.set(x, horizon, '─', "#FF4FD8")
	}
	return cv.String()
}

// renderRackEQ draws a rack graphic equaliser: a few fat channels of LED
// segments with unlit segments left visible, and frequency labels.
func renderRackEQ(levels []byte, width, height int) string {
	cv := newCanvas(width, height)
	segs := height
	if height >= 6 {
		segs = height - 1
	}
	n := clampInt((width+1)/6, 1, 10)
	chW := max(1, (width+1)/n-1)
	off := (width - (n*(chW+1) - 1)) / 2
	palette := []string{"#3BE477", "#C8E83E", "#FFB52E", "#FF4B3E"}
	labels := []string{"31", "62", "125", "250", "500", "1k", "2k", "4k", "8k", "16k"}
	for i := range n {
		lit := (groupLevel(levels, i, n)*segs + 254) / 255
		x0 := off + i*(chW+1)
		for s := range segs {
			y := segs - 1 - s
			color, ch := "#26262E", '▄'
			if s < lit {
				color = palette[clampInt(s*len(palette)/segs, 0, len(palette)-1)]
			}
			for k := range chW {
				cv.set(x0+k, y, ch, color)
			}
		}
		if segs < height {
			label := labels[i*len(labels)/n]
			if len(label) > chW {
				label = label[:chW]
			}
			cv.text(x0+(chW-len(label))/2, height-1, label, "#71717A")
		}
	}
	return cv.String()
}

// visualizerInnerSize returns the drawing area of a visualizer panel.
func visualizerInnerSize(width, height int) (int, int) {
	return width - 4, height - 2
}

// VisualizerBars returns how many bars fit in a visualizer panel of that width.
func VisualizerBars(width int) int {
	inner, _ := visualizerInnerSize(width, 0)
	return (inner + 1) / 2
}

// renderStyle draws one style into a width x height area.
func renderStyle(style VisualizerStyle, levels []byte, width, height, tick int) string {
	switch style {
	case VisualizerBarGraph:
		return renderBarGraph(levels, width, height)
	case VisualizerHeadUnit:
		return renderHeadUnit(levels, width, height)
	case VisualizerWinamp:
		return renderWinamp(levels, width, height)
	case VisualizerOutrun:
		return renderOutrun(levels, width, height)
	case VisualizerAnalogVU:
		return renderAnalogVU(levels, width, height)
	case VisualizerRackEQ:
		return renderRackEQ(levels, width, height)
	default:
		return renderVisualizer(levels, width, height)
	}
}

// RenderVisualizerPanel draws the selected style, or notice in its place.
func RenderVisualizerPanel(width, height int, levels []byte, notice string, style VisualizerStyle, tick int) string {
	if !IsVisualizerStyle(string(style)) {
		style = VisualizerCava
	}
	frame := Frame{Title: "Visualizer", Info: string(style), Footer: "V next"}
	innerWidth, innerHeight := visualizerInnerSize(width, height)
	if innerWidth < 1 || innerHeight < 1 || notice != "" {
		return frame.Render(width, height, message(notice, width-2, innerHeight))
	}
	lines := strings.Split(renderStyle(style, levels, innerWidth, innerHeight, tick), "\n")
	for i, l := range lines {
		lines[i] = " " + l
	}
	return frame.Render(width, height, lines)
}
