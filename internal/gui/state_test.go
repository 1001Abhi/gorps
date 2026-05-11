package gui

import (
	"testing"

	"github.com/1001Abhi/gorps/internal/game"
)

func TestPlayMoveNotifiesListeners(t *testing.T) {
	s := newMatchState(3)

	var calls int
	s.onChange(func() { calls++ })

	s.playMove(game.Rock)

	if calls != 1 {
		t.Fatalf("calls = %d, want 1", calls)
	}
	if s.lastRound == nil {
		t.Fatal("lastRound is nil")
	}
	if s.match.Rounds != 1 {
		t.Fatalf("Rounds = %d, want 1", s.match.Rounds)
	}
}

func TestPlayMoveIgnoredAfterMatchOver(t *testing.T) {
	s := newMatchState(1)
	s.match.Play(game.Rock, game.Scissors)
	if !s.match.IsOver() {
		t.Fatal("match should be over")
	}

	var calls int
	s.onChange(func() { calls++ })
	s.playMove(game.Paper)

	if calls != 0 {
		t.Fatalf("listener fired after match end (calls=%d)", calls)
	}
	if s.match.Rounds != 1 {
		t.Fatalf("Rounds = %d, want 1", s.match.Rounds)
	}
}

func TestResetClearsState(t *testing.T) {
	s := newMatchState(3)
	s.playMove(game.Rock)

	var calls int
	s.onChange(func() { calls++ })
	s.reset(5)

	if calls != 1 {
		t.Fatalf("calls = %d, want 1", calls)
	}
	if s.match.BestOf != 5 {
		t.Fatalf("BestOf = %d, want 5", s.match.BestOf)
	}
	if s.match.Rounds != 0 {
		t.Fatalf("Rounds = %d, want 0", s.match.Rounds)
	}
	if s.lastRound != nil {
		t.Fatal("lastRound not cleared")
	}
}
