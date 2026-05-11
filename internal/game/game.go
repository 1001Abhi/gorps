// Package game holds the rock-paper-scissors rules and match state.
package game

import "math/rand/v2"

type Move int

const (
	Rock Move = iota
	Paper
	Scissors
)

func (m Move) String() string {
	switch m {
	case Rock:
		return "Rock"
	case Paper:
		return "Paper"
	case Scissors:
		return "Scissors"
	default:
		return "?"
	}
}

// Result is a round outcome from the player's perspective.
type Result int

const (
	Draw Result = iota
	Win
	Loss
)

// Decide returns the outcome of a single round. The cyclic rule
// (rock < paper < scissors < rock) reduces to a single mod-3 check.
func Decide(player, computer Move) Result {
	if player == computer {
		return Draw
	}
	if (int(player)-int(computer)+3)%3 == 1 {
		return Win
	}
	return Loss
}

// RandomMove returns a uniformly random move. math/rand/v2 is auto-seeded.
func RandomMove() Move {
	return Move(rand.IntN(3))
}

type Round struct {
	Player   Move
	Computer Move
	Result   Result
}

// Match tracks the running score across rounds.
// BestOf == 0 means endless mode.
type Match struct {
	BestOf        int
	PlayerScore   int
	ComputerScore int
	Draws         int
	Rounds        int
}

func NewMatch(bestOf int) *Match {
	return &Match{BestOf: bestOf}
}

func (m *Match) Play(player, computer Move) Round {
	r := Round{Player: player, Computer: computer, Result: Decide(player, computer)}
	m.Rounds++
	switch r.Result {
	case Win:
		m.PlayerScore++
	case Loss:
		m.ComputerScore++
	case Draw:
		m.Draws++
	}
	return r
}

func (m *Match) IsOver() bool {
	if m.BestOf <= 0 {
		return false
	}
	needed := m.BestOf/2 + 1
	return m.PlayerScore >= needed || m.ComputerScore >= needed
}

// Outcome returns who's currently ahead.
func (m *Match) Outcome() Result {
	switch {
	case m.PlayerScore > m.ComputerScore:
		return Win
	case m.ComputerScore > m.PlayerScore:
		return Loss
	default:
		return Draw
	}
}
