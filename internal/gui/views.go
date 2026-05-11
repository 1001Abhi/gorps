package gui

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/1001Abhi/gorps/internal/game"
)

type matchMode struct {
	label  string
	bestOf int
}

var matchModes = []matchMode{
	{"Best of 3", 3},
	{"Best of 5", 5},
	{"Best of 7", 7},
	{"Endless", 0},
}

func modeLabels() []string {
	labels := make([]string, len(matchModes))
	for i, m := range matchModes {
		labels[i] = m.label
	}
	return labels
}

func modeFromLabel(label string) matchMode {
	for _, m := range matchModes {
		if m.label == label {
			return m
		}
	}
	return matchModes[0]
}

func modeName(bestOf int) string {
	if bestOf == 0 {
		return "Endless"
	}
	return fmt.Sprintf("Best of %d", bestOf)
}

func (a *App) buildTopBar() fyne.CanvasObject {
	title := widget.NewLabelWithStyle(appTitle,
		fyne.TextAlignLeading, fyne.TextStyle{Bold: true})

	modePicker := widget.NewSelect(modeLabels(), func(label string) {
		a.state.reset(modeFromLabel(label).bestOf)
	})
	modePicker.SetSelected(matchModes[0].label)

	resetButton := widget.NewButtonWithIcon("Reset", theme.MediaReplayIcon(), func() {
		a.state.reset(a.state.match.BestOf)
	})

	return container.NewBorder(nil, nil, title, container.NewHBox(modePicker, resetButton))
}

func (a *App) buildScoreboard() fyne.CanvasObject {
	youHeading := centeredBold("You")
	compHeading := centeredBold("Computer")
	youScore := centeredBold("0")
	compScore := centeredBold("0")
	roundLine := widget.NewLabelWithStyle("",
		fyne.TextAlignCenter, fyne.TextStyle{Italic: true})

	refresh := func() {
		youScore.SetText(fmt.Sprintf("%d", a.state.match.PlayerScore))
		compScore.SetText(fmt.Sprintf("%d", a.state.match.ComputerScore))
		roundLine.SetText(roundCaption(a.state))
	}
	refresh()
	a.state.onChange(refresh)

	return container.NewVBox(
		container.NewGridWithColumns(2, youHeading, compHeading),
		container.NewGridWithColumns(2, youScore, compScore),
		roundLine,
	)
}

func (a *App) buildMovePad() fyne.CanvasObject {
	return container.NewGridWithColumns(3,
		newMoveButton("Rock", "✊", func() { a.state.playMove(game.Rock) }),
		newMoveButton("Paper", "✋", func() { a.state.playMove(game.Paper) }),
		newMoveButton("Scissors", "✌", func() { a.state.playMove(game.Scissors) }),
	)
}

func (a *App) buildLastRoundLine() fyne.CanvasObject {
	label := widget.NewLabelWithStyle("",
		fyne.TextAlignCenter, fyne.TextStyle{Italic: true})

	refresh := func() { label.SetText(lastRoundCaption(a.state)) }
	refresh()
	a.state.onChange(refresh)

	return label
}

// registerMatchOverDialog opens the dialog once per match. The local
// flag resets when reset() restarts the match.
func (a *App) registerMatchOverDialog() {
	var shown bool
	a.state.onChange(func() {
		if !a.state.match.IsOver() {
			shown = false
			return
		}
		if shown {
			return
		}
		shown = true
		a.showMatchOverDialog()
	})
}

func (a *App) showMatchOverDialog() {
	m := a.state.match
	body := fmt.Sprintf("%s\n\nFinal score: You %d - Computer %d\nRounds played: %d (%d draws)",
		matchVerdict(m.Outcome()), m.PlayerScore, m.ComputerScore, m.Rounds, m.Draws)

	dialog.ShowConfirm("Match Over", body+"\n\nPlay another match?",
		func(replay bool) {
			if !replay {
				a.fyneApp.Quit()
				return
			}
			a.state.reset(m.BestOf)
		},
		a.window,
	)
}

func centeredBold(text string) *widget.Label {
	return widget.NewLabelWithStyle(text, fyne.TextAlignCenter, fyne.TextStyle{Bold: true})
}

func newMoveButton(name, glyph string, onTap func()) *widget.Button {
	btn := widget.NewButton(fmt.Sprintf("%s  %s", glyph, name), onTap)
	btn.Importance = widget.HighImportance
	return btn
}

func roundCaption(s *matchState) string {
	return fmt.Sprintf("Round %d · %s", s.match.Rounds+1, modeName(s.match.BestOf))
}

func lastRoundCaption(s *matchState) string {
	if s.lastRound == nil {
		return "Press Rock, Paper, or Scissors to begin."
	}
	r := *s.lastRound
	return fmt.Sprintf("You played %s, computer played %s - %s.",
		r.Player, r.Computer, roundVerdict(r.Result))
}

func roundVerdict(r game.Result) string {
	switch r {
	case game.Win:
		return "you won"
	case game.Loss:
		return "computer won"
	default:
		return "draw"
	}
}

func matchVerdict(r game.Result) string {
	switch r {
	case game.Win:
		return "You won the match!"
	case game.Loss:
		return "Computer won the match."
	default:
		return "The match ended in a tie."
	}
}
