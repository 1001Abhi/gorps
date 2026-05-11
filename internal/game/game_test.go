package game

import "testing"

func TestDecide(t *testing.T) {
	tests := []struct {
		name     string
		player   Move
		computer Move
		want     Result
	}{
		{"rock vs rock", Rock, Rock, Draw},
		{"paper vs paper", Paper, Paper, Draw},
		{"scissors vs scissors", Scissors, Scissors, Draw},

		{"rock beats scissors", Rock, Scissors, Win},
		{"paper beats rock", Paper, Rock, Win},
		{"scissors beats paper", Scissors, Paper, Win},

		{"scissors loses to rock", Scissors, Rock, Loss},
		{"rock loses to paper", Rock, Paper, Loss},
		{"paper loses to scissors", Paper, Scissors, Loss},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := Decide(tc.player, tc.computer); got != tc.want {
				t.Fatalf("Decide(%v, %v) = %v, want %v", tc.player, tc.computer, got, tc.want)
			}
		})
	}
}

func TestMatchScoringAndCompletion(t *testing.T) {
	m := NewMatch(3) // first to 2 wins

	m.Play(Rock, Scissors)
	if m.PlayerScore != 1 || m.IsOver() {
		t.Fatalf("after round 1 want 1-0 not over, got %d-%d over=%v",
			m.PlayerScore, m.ComputerScore, m.IsOver())
	}

	m.Play(Rock, Paper)
	if m.ComputerScore != 1 || m.IsOver() {
		t.Fatalf("after round 2 want 1-1 not over, got %d-%d over=%v",
			m.PlayerScore, m.ComputerScore, m.IsOver())
	}

	m.Play(Scissors, Scissors) // a draw must not advance the match
	if m.Draws != 1 || m.IsOver() {
		t.Fatalf("after a draw want draws=1 not over, got draws=%d over=%v",
			m.Draws, m.IsOver())
	}

	m.Play(Paper, Rock) // clinching win
	if !m.IsOver() {
		t.Fatal("match should be over after the clinch")
	}
	if got := m.Outcome(); got != Win {
		t.Fatalf("Outcome() = %v, want Win", got)
	}
	if m.Rounds != 4 {
		t.Fatalf("Rounds = %d, want 4", m.Rounds)
	}
}

func TestEndlessMatchNeverEnds(t *testing.T) {
	m := NewMatch(0)
	for range 100 {
		m.Play(Rock, Scissors)
	}
	if m.IsOver() {
		t.Fatal("endless match should never report over")
	}
	if m.PlayerScore != 100 {
		t.Fatalf("PlayerScore = %d, want 100", m.PlayerScore)
	}
}

func TestOutcomeReflectsCurrentLeader(t *testing.T) {
	m := NewMatch(0)
	if got := m.Outcome(); got != Draw {
		t.Fatalf("empty match Outcome = %v, want Draw", got)
	}

	m.Play(Rock, Scissors)
	if got := m.Outcome(); got != Win {
		t.Fatalf("after a win Outcome = %v, want Win", got)
	}

	m.Play(Rock, Paper)
	m.Play(Rock, Paper)
	if got := m.Outcome(); got != Loss {
		t.Fatalf("after computer leads Outcome = %v, want Loss", got)
	}
}

func TestRandomMoveStaysInRange(t *testing.T) {
	for range 1000 {
		m := RandomMove()
		if m < Rock || m > Scissors {
			t.Fatalf("RandomMove returned out-of-range value: %d", m)
		}
	}
}
