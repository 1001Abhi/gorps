package gui

import "github.com/1001Abhi/gorps/internal/game"

// matchState owns the current Match and notifies subscribed widgets
// after every change.
type matchState struct {
	match     *game.Match
	lastRound *game.Round
	listeners []func()
}

func newMatchState(bestOf int) *matchState {
	return &matchState{match: game.NewMatch(bestOf)}
}

// playMove records the user's choice against a random computer move.
// Calls after the match ends are ignored.
func (s *matchState) playMove(player game.Move) {
	if s.match.IsOver() {
		return
	}
	round := s.match.Play(player, game.RandomMove())
	s.lastRound = &round
	s.notify()
}

func (s *matchState) reset(bestOf int) {
	s.match = game.NewMatch(bestOf)
	s.lastRound = nil
	s.notify()
}

func (s *matchState) onChange(fn func()) {
	s.listeners = append(s.listeners, fn)
}

func (s *matchState) notify() {
	for _, fn := range s.listeners {
		fn()
	}
}
