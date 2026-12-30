package kept

import "sync"

// Standing follows how large a window is, to remember how a person left it. The system
// tells it on threads of its own.
type Standing struct {
	mu sync.Mutex
	// first is the size the window opened with, which nobody chose, and now the one it has.
	first, now Window
}

// See takes in the size of the window. One that fills the screen keeps the size it goes
// back to, and one that is put away has none.
func (s *Standing) See(width, height int, maximised bool) {
	if width <= 0 || height <= 0 {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	was := s.now
	s.now = Window{width, height, maximised}
	if maximised {
		s.now.Width, s.now.Height = was.Width, was.Height
	}
	if s.first == (Window{}) {
		s.first = s.now
	}
}

// Left is how the window was left, or nothing when that is how it opened. began is how it
// was asked to open, for the size of one that filled the screen all the time.
func (s *Standing) Left(began Window) *Window {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.now == s.first {
		return nil
	}
	left := s.now
	if left.Width == 0 {
		left.Width, left.Height = began.Width, began.Height
	}
	return &left
}
