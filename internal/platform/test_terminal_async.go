package platform

import (
	"sync"
	"time"
)

// AsyncEventFeeder allows feeding events asynchronously during test execution
type AsyncEventFeeder struct {
	terminal *TestTerminal
	mu       sync.Mutex
	stopCh   chan struct{}
	wg       sync.WaitGroup
}

// NewAsyncEventFeeder creates a new async event feeder
func NewAsyncEventFeeder(terminal *TestTerminal) *AsyncEventFeeder {
	return &AsyncEventFeeder{
		terminal: terminal,
		stopCh:   make(chan struct{}),
	}
}

// StartDragSequence starts an async sequence that simulates dragging
func (f *AsyncEventFeeder) StartDragSequence(startX, startY, endX, endY int, duration time.Duration) {
	f.wg.Add(1)
	go func() {
		defer f.wg.Done()
		
		// Calculate intermediate positions
		steps := 5
		deltaX := float64(endX - startX) / float64(steps)
		deltaY := float64(endY - startY) / float64(steps)
		stepDelay := duration / time.Duration(steps)
		
		// Generate mouse move events
		for i := 1; i <= steps; i++ {
			select {
			case <-f.stopCh:
				return
			case <-time.After(stepDelay):
				x := startX + int(deltaX*float64(i))
				y := startY + int(deltaY*float64(i))
				f.terminal.QueueMouseEvent(x, y, 1, MouseDrag)
			}
		}
		
		// Final mouse up event
		select {
		case <-f.stopCh:
			return
		case <-time.After(10 * time.Millisecond):
			f.terminal.QueueMouseEvent(endX, endY, 0, MouseRelease)
		}
	}()
}

// Stop stops any async event generation
func (f *AsyncEventFeeder) Stop() {
	close(f.stopCh)
	f.wg.Wait()
}

// Enhanced test terminal methods
func (t *TestTerminal) GetAsyncFeeder() *AsyncEventFeeder {
	return NewAsyncEventFeeder(t)
}