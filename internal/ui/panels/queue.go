package panels

import (
	"slices"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/sebasreateguib/applemusictui/internal/models"
	"github.com/sebasreateguib/applemusictui/internal/ui/theme"
)

// QueuePanel lists the current track, with those before and after it.
type QueuePanel struct {
	tracks        []models.QueueTrack
	current       int    // position of the current track in tracks
	note          string // shown below the tracks
	cur           cursor
	width, height int
	focused       bool
	revision      int // grows with every change to what View shows
}

func NewQueuePanel() QueuePanel { return QueuePanel{} }

// SetTracks replaces the tracks; note, if any, is shown below them.
func (q *QueuePanel) SetTracks(tracks []models.QueueTrack, note string) {
	if slices.Equal(q.tracks, tracks) && q.note == note {
		return
	}
	q.tracks, q.note = tracks, note
	q.current = max(0, slices.IndexFunc(tracks, func(qt models.QueueTrack) bool { return qt.IsCurrent }))
	q.cur.setTotal(len(tracks))
	q.cur.set(q.current)
	q.scrollToCurrent()
	q.revision++
}

func (q *QueuePanel) SetSize(width, height int) {
	q.width, q.height = width, height
	q.cur.setRows(height - 2)
	q.scrollToCurrent()
	q.revision++
}

// scrollToCurrent shows a few of the tracks that came before the current one,
// and leaves the rest of the panel to those that follow.
func (q *QueuePanel) scrollToCurrent() {
	q.cur.top = q.current - min(3, q.cur.rows/4)
	q.cur.move(0)
}

func (q *QueuePanel) SetFocused(focused bool) {
	if q.focused != focused {
		q.focused = focused
		q.revision++
	}
}

func (q *QueuePanel) HandleKey(key string) {
	if q.cur.handleKey(key) {
		q.revision++
	}
}

// Selected returns the selected track, or nil if there are none.
func (q *QueuePanel) Selected() *models.QueueTrack {
	if len(q.tracks) == 0 {
		return nil
	}
	qt := q.tracks[q.cur.index]
	return &qt
}

// Revision changes whenever View would render something else.
func (q *QueuePanel) Revision() int { return q.revision }

func (q *QueuePanel) View() string {
	inner := q.width - 2
	frame := Frame{
		Key: "5", Title: "Up Next", Focused: q.focused,
		Top: q.cur.top, Visible: q.cur.rows, Total: len(q.tracks),
	}
	if len(q.tracks) == 0 {
		return frame.Render(q.width, q.height, message("Nothing queued", inner, q.height-2))
	}

	from, to := q.cur.window()
	lines := make([]string, 0, to-from)
	for i := from; i < to; i++ {
		lines = append(lines, q.row(i, inner))
	}
	if q.note != "" {
		lines = append(lines, "")
		for _, l := range strings.Split(ansi.Wordwrap(q.note, max(1, inner-4), ""), "\n") {
			lines = append(lines, "  "+theme.Dim.Render(l))
		}
	}
	return frame.Render(q.width, q.height, lines)
}

func (q *QueuePanel) row(i, width int) string {
	qt := q.tracks[i]
	name, artist := theme.Text, theme.Dim
	marker := "  "
	if i < q.current { // already played
		name = theme.Dim
	}
	if qt.IsCurrent {
		marker = "▶ "
		name = theme.Active
	}
	if i == q.cur.index && q.focused {
		name = name.Background(theme.SelectedBg).Bold(true)
		artist = artist.Background(theme.SelectedBg)
	}

	text := " " + marker + ansi.Truncate(qt.Track.Name, max(0, width-4), "…")
	rest := width - ansi.StringWidth(text)
	by := ""
	if rest >= 8 {
		by = ansi.Truncate("  "+qt.Track.Artist, rest-1, "…")
	}
	return name.Render(text) + artist.Render(Fit(by, max(0, rest)))
}
