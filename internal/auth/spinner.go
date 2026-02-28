package auth

import (
	"fmt"
	"os"
	"sync"
	"time"
)

var spinnerFrames = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

// Spinner provides an animated terminal spinner with a message.
type Spinner struct {
	mu      sync.Mutex
	message string
	stop    chan struct{}
	done    sync.WaitGroup
	started time.Time
}

// NewSpinner creates a spinner that shows an animated indicator with the given message.
func NewSpinner(message string) *Spinner {
	return &Spinner{
		message: message,
		stop:    make(chan struct{}),
	}
}

// Start begins the spinner animation in a background goroutine.
func (s *Spinner) Start() {
	s.started = time.Now()
	s.done.Add(1)

	go func() {
		defer s.done.Done()
		i := 0
		for {
			select {
			case <-s.stop:
				fmt.Fprintf(os.Stdout, "\r\033[K")
				return
			default:
				s.mu.Lock()
				msg := s.message
				elapsed := time.Since(s.started).Truncate(time.Second)
				s.mu.Unlock()

				if elapsed >= 5*time.Second {
					fmt.Fprintf(os.Stdout, "\r\033[K%s %s (%s)", spinnerFrames[i%len(spinnerFrames)], msg, elapsed)
				} else {
					fmt.Fprintf(os.Stdout, "\r\033[K%s %s", spinnerFrames[i%len(spinnerFrames)], msg)
				}

				i++
				time.Sleep(80 * time.Millisecond)
			}
		}
	}()
}

// Update changes the spinner message while it's running.
func (s *Spinner) Update(message string) {
	s.mu.Lock()
	s.message = message
	s.mu.Unlock()
}

// Stop halts the spinner and clears the line.
func (s *Spinner) Stop() {
	close(s.stop)
	s.done.Wait()
}

// StopWithMessage halts the spinner and prints a final message on the cleared line.
func (s *Spinner) StopWithMessage(message string) {
	close(s.stop)
	s.done.Wait()
	fmt.Fprintf(os.Stdout, "\r\033[K%s\n", message)
}
