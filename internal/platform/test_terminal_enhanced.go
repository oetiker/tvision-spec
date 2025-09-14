package platform

import (
	"sync"
	"time"
	"github.com/gdamore/tcell/v2"
)

// EnhancedTestTerminal provides better event simulation for modal operations
type EnhancedTestTerminal struct {
	*TestTerminal
	
	// Event delivery system
	eventChan      chan tcell.Event
	eventGenerator *EventGenerator
	mu             sync.Mutex
}

// NewEnhancedTestTerminal creates a test terminal with async event delivery
func NewEnhancedTestTerminal(width, height int) *EnhancedTestTerminal {
	return &EnhancedTestTerminal{
		TestTerminal: NewTestTerminal(width, height),
		eventChan:    make(chan tcell.Event, 100),
	}
}

// EventGenerator runs in a goroutine to deliver events asynchronously
type EventGenerator struct {
	terminal *EnhancedTestTerminal
	stopCh   chan struct{}
	wg       sync.WaitGroup
}

// Start begins the event generator
func (t *EnhancedTestTerminal) Start() {
	t.eventGenerator = &EventGenerator{
		terminal: t,
		stopCh:   make(chan struct{}),
	}
	
	// Start goroutine that moves events from queue to channel
	t.eventGenerator.wg.Add(1)
	go func() {
		defer t.eventGenerator.wg.Done()
		
		ticker := time.NewTicker(1 * time.Millisecond)
		defer ticker.Stop()
		
		for {
			select {
			case <-t.eventGenerator.stopCh:
				return
			case <-ticker.C:
				// Check if there are queued events to deliver
				t.mu.Lock()
				if t.eventIndex < len(t.eventQueue) {
					event := t.eventQueue[t.eventIndex]
					t.eventIndex++
					t.mu.Unlock()
					
					// Deliver to channel (non-blocking)
					select {
					case t.eventChan <- event:
					default:
						// Channel full, put it back
						t.mu.Lock()
						t.eventIndex--
						t.mu.Unlock()
					}
				} else {
					t.mu.Unlock()
				}
			}
		}
	}()
}

// Stop stops the event generator
func (t *EnhancedTestTerminal) Stop() {
	if t.eventGenerator != nil {
		close(t.eventGenerator.stopCh)
		t.eventGenerator.wg.Wait()
	}
}

// WaitForEventAsync waits for events from the async channel
func (t *EnhancedTestTerminal) WaitForEventAsync(timeout time.Duration) tcell.Event {
	select {
	case event := <-t.eventChan:
		return event
	case <-time.After(timeout):
		return nil
	}
}

// SimulateDrag queues a realistic drag sequence
func (t *EnhancedTestTerminal) SimulateDrag(startX, startY, endX, endY int, duration time.Duration) {
	// Queue mouse down immediately
	t.QueueMouseEvent(startX, startY, 1, MousePress)
	
	// Calculate drag path
	steps := 10
	deltaX := float64(endX-startX) / float64(steps)
	deltaY := float64(endY-startY) / float64(steps)
	
	// Queue intermediate drag events
	for i := 1; i <= steps; i++ {
		x := startX + int(deltaX*float64(i))
		y := startY + int(deltaY*float64(i))
		t.QueueMouseEvent(x, y, 1, MouseDrag)
	}
	
	// Queue mouse up
	t.QueueMouseEvent(endX, endY, 0, MouseRelease)
}

// SimulateRealisticDrag adds delays between events for more realistic simulation
func (t *EnhancedTestTerminal) SimulateRealisticDrag(startX, startY, endX, endY int) {
	go func() {
		// Initial press
		t.QueueMouseEvent(startX, startY, 1, MousePress)
		time.Sleep(10 * time.Millisecond)
		
		// Intermediate positions
		steps := 5
		for i := 1; i <= steps; i++ {
			x := startX + (endX-startX)*i/steps
			y := startY + (endY-startY)*i/steps
			t.QueueMouseEvent(x, y, 1, MouseDrag)
			time.Sleep(20 * time.Millisecond)
		}
		
		// Release
		t.QueueMouseEvent(endX, endY, 0, MouseRelease)
	}()
}