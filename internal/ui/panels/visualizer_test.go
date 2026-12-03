package panels

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestVisualizerStylesRenderPanelAtRequestedSize(t *testing.T) {
	styles := []VisualizerStyle{
		VisualizerCava,
		VisualizerBarGraph,
		VisualizerHeadUnit,
		VisualizerAnalogVU,
		VisualizerWinamp,
		VisualizerOutrun,
		VisualizerRackEQ,
	}
	levels := []byte{10, 70, 180, 255, 120, 35, 200, 80}

	for _, style := range styles {
		t.Run(string(style), func(t *testing.T) {
			got := RenderVisualizerPanel(64, 8, levels, "", style, 13)
			lines := strings.Split(got, "\n")
			if len(lines) != 8 {
				t.Fatalf("got %d rows, want 8", len(lines))
			}
			for i, line := range lines {
				if width := ansi.StringWidth(line); width != 64 {
					t.Errorf("row %d has width %d, want 64", i, width)
				}
			}
			if !strings.Contains(got, string(style)) {
				t.Errorf("panel does not identify style %q", style)
			}
		})
	}
}

func TestVisualizerStyleCycle(t *testing.T) {
	if got := NextVisualizerStyle(string(VisualizerCava)); got != VisualizerBarGraph {
		t.Fatalf("next style after Cava = %q, want %q", got, VisualizerBarGraph)
	}
	if got := NextVisualizerStyle(string(VisualizerRackEQ)); got != VisualizerCava {
		t.Fatalf("next style after RackEq = %q, want %q", got, VisualizerCava)
	}
	if got := NextVisualizerStyle("invalid"); got != VisualizerBarGraph {
		t.Fatalf("next style after invalid value = %q, want %q", got, VisualizerBarGraph)
	}
}

// Every style must draw its own shape: if two only differ by colour, cycling
// through them looks like nothing changed.
func TestVisualizerStylesLookDifferent(t *testing.T) {
	levels := []byte{10, 70, 180, 255, 120, 35, 200, 80, 140, 20, 220, 90}
	for _, size := range []struct{ w, h int }{{60, 4}, {60, 6}, {60, 10}, {120, 8}} {
		seen := map[string]VisualizerStyle{}
		for _, style := range visualizerStyles {
			body := renderStyle(style, levels, size.w, size.h, 5)
			lines := strings.Split(body, "\n")
			if len(lines) != size.h {
				t.Fatalf("%s %dx%d: got %d rows", style, size.w, size.h, len(lines))
			}
			for i, line := range lines {
				if w := ansi.StringWidth(line); w != size.w {
					t.Errorf("%s %dx%d row %d has width %d", style, size.w, size.h, i, w)
				}
			}
			shape := ansi.Strip(body)
			if other, ok := seen[shape]; ok {
				t.Errorf("%s and %s draw the same shape at %dx%d", style, other, size.w, size.h)
			}
			seen[shape] = style
		}
	}
}

func TestVisualizerStylesHandleNoAudioAndTinySizes(t *testing.T) {
	for _, style := range visualizerStyles {
		for _, levels := range [][]byte{nil, {0, 0, 0}, {255}} {
			for _, size := range []struct{ w, h int }{{1, 1}, {5, 2}, {12, 3}, {30, 4}} {
				body := renderStyle(style, levels, size.w, size.h, 0)
				if got := strings.Count(body, "\n") + 1; got != size.h {
					t.Errorf("%s %dx%d levels=%v: got %d rows", style, size.w, size.h, levels, got)
				}
			}
		}
	}
}
