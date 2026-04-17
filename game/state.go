package game

import (
	"fmt"
	"math/rand/v2"
	"sort"

	"github.com/nille/wikitimeline/wiki"
)

const EventsPerRound = 5
const MaxRetries = 30

type State struct {
	Events   []wiki.Event
	Correct  []wiki.Event
	Cursor   int
	Grabbed  bool
	Round    int
	Score    int
	Total    int
	Revealed bool
	Loading  bool
	Done     bool
	Rounds   int
}

func New(rounds int) *State {
	return &State{Rounds: rounds, Round: 1, Loading: true}
}

// FetchRound fetches events from Wikipedia. Returns shuffled events and correct order.
// This is a pure function safe to call from a tea.Cmd goroutine.
func FetchRound(client *wiki.Client) ([]wiki.Event, []wiki.Event, error) {
	var events []wiki.Event
	attempts := 0
	for len(events) < EventsPerRound && attempts < MaxRetries {
		attempts++
		ev, err := client.FetchDatedEvent()
		if err != nil || ev == nil {
			continue
		}
		dup := false
		for _, existing := range events {
			if existing.Year == ev.Year {
				dup = true
				break
			}
		}
		if !dup {
			events = append(events, *ev)
		}
	}

	if len(events) < 3 {
		return nil, nil, fmt.Errorf("could only find %d events with dates", len(events))
	}

	correct := make([]wiki.Event, len(events))
	copy(correct, events)
	sort.Slice(correct, func(i, j int) bool {
		return correct[i].Year < correct[j].Year
	})

	rand.Shuffle(len(events), func(i, j int) {
		events[i], events[j] = events[j], events[i]
	})

	return events, correct, nil
}

// SetRound applies fetched events to the state. Called from Update on roundLoadedMsg.
func (s *State) SetRound(events, correct []wiki.Event) {
	s.Events = events
	s.Correct = correct
	s.Cursor = 0
	s.Grabbed = false
	s.Revealed = false
	s.Loading = false
}

func (s *State) MoveUp() {
	if s.Revealed || len(s.Events) == 0 {
		return
	}
	if s.Grabbed && s.Cursor > 0 {
		s.Events[s.Cursor], s.Events[s.Cursor-1] = s.Events[s.Cursor-1], s.Events[s.Cursor]
		s.Cursor--
	} else if !s.Grabbed && s.Cursor > 0 {
		s.Cursor--
	}
}

func (s *State) MoveDown() {
	if s.Revealed || len(s.Events) == 0 {
		return
	}
	if s.Grabbed && s.Cursor < len(s.Events)-1 {
		s.Events[s.Cursor], s.Events[s.Cursor+1] = s.Events[s.Cursor+1], s.Events[s.Cursor]
		s.Cursor++
	} else if !s.Grabbed && s.Cursor < len(s.Events)-1 {
		s.Cursor++
	}
}

func (s *State) ToggleGrab() {
	if !s.Revealed {
		s.Grabbed = !s.Grabbed
	}
}

func (s *State) Submit() {
	if s.Revealed {
		return
	}
	s.Revealed = true

	correct := 0
	for i, ev := range s.Events {
		if i < len(s.Correct) && ev.Title == s.Correct[i].Title {
			correct++
		}
	}
	s.Score += correct
	s.Total += len(s.Events)
}

func (s *State) NextRound() bool {
	if s.Round >= s.Rounds {
		s.Done = true
		return false
	}
	s.Round++
	s.Loading = true
	return true
}

func (s *State) Accuracy() float64 {
	if s.Total == 0 {
		return 0
	}
	return float64(s.Score) / float64(s.Total) * 100
}
