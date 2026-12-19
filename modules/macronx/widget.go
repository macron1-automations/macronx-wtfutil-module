package macronx

import (
	"fmt"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
	"github.com/wtfutil/wtf/view"
)

// Widget represents the wtfutil widget for Macronx inbox counts.
type Widget struct {
	view.TextWidget

	client   *Client
	settings *Settings
	counts   InboxCounts
	err      error
}

// NewWidget creates and initializes a new Macronx widget.
func NewWidget(tviewApp *tview.Application, redrawChan chan bool, pages *tview.Pages, settings *Settings) *Widget {
	widget := &Widget{
		TextWidget: view.NewTextWidget(tviewApp, redrawChan, pages, settings.Common),
		client:     NewClient(settings.apiURL, settings.apiToken),
		settings:   settings,
	}

	widget.initializeKeyboardControls()

	return widget
}

// Refresh fetches the latest inbox counts from the Macronx API and redraws the widget.
func (widget *Widget) Refresh() {
	counts, err := widget.client.FetchInboxCounts()
	widget.display(counts, err)
}

func (widget *Widget) display(counts InboxCounts, err error) {
	widget.Redraw(func() (string, string, bool) {
		title := widget.CommonSettings().Title

		if err != nil {
			return title, fmt.Sprintf("[red]Error: %v[white]", err), false
		}

		content := formatCounts(counts)

		return title, content, false
	})
}

func formatCount(n int) string {
	if n == 0 {
		return fmt.Sprintf("[gray](%d)[white]", n)
	}
	return fmt.Sprintf("[white](%d)[white]", n)
}

func formatCounts(counts InboxCounts) string {
	return fmt.Sprintf(
		" [orange]Unprocessed:[white] %s\n [green]Processed:[white]   %s\n [cyan]Archived:[white]    %s",
		formatCount(counts.Unprocessed),
		formatCount(counts.Processed),
		formatCount(counts.Archived),
	)
}

func (widget *Widget) initializeKeyboardControls() {
	widget.SetKeyboardChar("r", widget.Refresh, "Refresh widget")
	widget.View.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Rune() == 'r' {
			go widget.Refresh()
			return nil
		}
		return event
	})
}
