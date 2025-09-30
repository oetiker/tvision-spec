package tvision

import (
	"crypto/sha256"
	"fmt"
	"time"
)

// ============================================================================
// Visual Testing Synchronization Helpers
// ============================================================================
//
// WHY: Visual tests need to know when the application is truly stable after
// user input. This means all event cascades complete, all animations finish,
// and the screen stops changing. These helpers provide that capability.
//
// HOW: Uses the event diagnostics API to check system state, combined with
// screen hashing to detect visual changes.

// WaitForStable waits until the application is stable after user input
// WHY: Tests need deterministic timing - not arbitrary sleeps
// HOW: Checks event queue, animations, modal state, and screen changes
// GOTCHA: May timeout if app has continuous animations or timers
func (vt *VisualTest) WaitForStable(timeout time.Duration) error {
	deadline := time.Now().Add(timeout)

	// Initial wait to let events start processing
	// WHY: User input takes a moment to propagate through the system
	time.Sleep(20 * time.Millisecond)

	lastDebugTime := time.Now()
	for time.Now().Before(deadline) {
		// Get current diagnostics
		diag := vt.app.GetEventDiagnostics()

		// Debug logging every 100ms to avoid spam
		if time.Since(lastDebugTime) > 100*time.Millisecond {
			LogDebug("WaitForStable: UserActive=%v, QueueDepth=%d, VisualPending=%v, Modal=%v",
				diag.UserEventActive, diag.EventQueueDepth,
				diag.PendingVisualUpdates, diag.ModalActive)
			lastDebugTime = time.Now()
		}

		// Check for complete stability
		// WHY: Menu capture handlers are considered "modal" but are actually stable
		// We check screen stability even when capture handlers are active
		if !diag.UserEventActive &&           // No user event processing
			diag.EventQueueDepth == 0 &&       // No queued events
			!diag.PendingVisualUpdates {       // No pending animations
			// Note: Removed ModalActive check - menus use capture handlers

			// Additional screen stability check
			// WHY: Even when events are done, screen might still be updating
			if vt.checkScreenStable(50 * time.Millisecond) {
				LogDebug("WaitForStable: Application is stable!")
				return nil // Truly stable!
			}
		}

		// If visual updates pending, wait for them intelligently
		if diag.PendingVisualUpdates {
			waitTime := time.Until(diag.NextVisualUpdateTime)
			if waitTime > 0 {
				// Wait until just after the update time
				// Add small buffer to ensure update has fired
				sleepTime := waitTime + 5*time.Millisecond
				if sleepTime > 20*time.Millisecond {
					sleepTime = 20 * time.Millisecond // Cap to avoid long waits
				}
				time.Sleep(sleepTime)
			} else {
				// Update time has passed but not cleaned yet
				time.Sleep(5 * time.Millisecond)
			}
		} else {
			// No specific wait target, use small polling interval
			time.Sleep(10 * time.Millisecond)
		}
	}

	// Timeout - provide diagnostic information
	diag := vt.app.GetEventDiagnostics()
	return fmt.Errorf("timeout waiting for stability after %v\n"+
		"Final state: UserActive=%v, QueueDepth=%d, VisualPending=%v, Modal=%v",
		timeout, diag.UserEventActive, diag.EventQueueDepth,
		diag.PendingVisualUpdates, diag.ModalActive)
}

// checkScreenStable detects if the screen content is changing
// WHY: Screen might be updating even when no events are pending
// HOW: Compare screen hashes over time to detect changes
func (vt *VisualTest) checkScreenStable(duration time.Duration) bool {
	hash1 := vt.getScreenHash()
	time.Sleep(duration)
	hash2 := vt.getScreenHash()
	return hash1 == hash2
}

// WaitForEventProcessing waits for current events to be processed and screen flushed
// but does NOT wait for animations to complete. This is used by AssertSnapshotImmediate
// to capture the screen state during animations.
// WHY: We need to capture button pressed state while it's animating, not after
// HOW: Waits for event queue to empty and ensures screen is flushed, ignoring PendingVisualUpdates
func (vt *VisualTest) WaitForEventProcessing(timeout time.Duration) error {
	deadline := time.Now().Add(timeout)

	// Initial wait to let events start processing
	// WHY: User input takes a moment to propagate through the system
	time.Sleep(20 * time.Millisecond)

	lastDebugTime := time.Now()
	for time.Now().Before(deadline) {
		// Get current diagnostics
		diag := vt.app.GetEventDiagnostics()

		// Debug logging every 100ms to avoid spam
		if time.Since(lastDebugTime) > 100*time.Millisecond {
			LogDebug("WaitForEventProcessing: UserActive=%v, QueueDepth=%d, VisualPending=%v",
				diag.UserEventActive, diag.EventQueueDepth, diag.PendingVisualUpdates)
			lastDebugTime = time.Now()
		}

		// Check if immediate event processing is done
		// WHY: We only care that the immediate consequences of user input are processed
		// We explicitly IGNORE PendingVisualUpdates because we want to capture during animation
		if !diag.UserEventActive &&           // No user event being processed right now
			diag.EventQueueDepth == 0 {        // No events waiting to be processed

			// Do a quick screen stability check (very short)
			// WHY: We want to ensure the screen has been flushed at least once
			// but we don't wait for animations to stop changing it
			if vt.checkScreenStable(5 * time.Millisecond) {
				LogDebug("WaitForEventProcessing: Events processed, screen drawn")
				return nil
			}
		}

		// Small polling interval
		time.Sleep(5 * time.Millisecond)
	}

	// Timeout - provide diagnostic information
	diag := vt.app.GetEventDiagnostics()
	return fmt.Errorf("timeout waiting for event processing after %v\n"+
		"Final state: UserActive=%v, QueueDepth=%d",
		timeout, diag.UserEventActive, diag.EventQueueDepth)
}

// getScreenHash computes a hash of the current screen content
// WHY: Need to detect visual changes without comparing entire buffers
func (vt *VisualTest) getScreenHash() string {
	if vt.terminal == nil {
		return ""
	}

	// Get current screen snapshot
	snapshot := vt.terminal.CaptureSnapshot("", "")
	// CaptureSnapshot doesn't return nil, so no need to check

	// Hash the content
	h := sha256.New()
	for y := 0; y < len(snapshot.Content); y++ {
		for x := 0; x < len(snapshot.Content[y]); x++ {
			cell := &snapshot.Content[y][x]
			// Include character and colors in hash
			h.Write([]byte{byte(cell.Rune)})
			h.Write([]byte{byte(cell.Foreground >> 8), byte(cell.Foreground & 0xFF)})
			h.Write([]byte{byte(cell.Background >> 8), byte(cell.Background & 0xFF)})
		}
	}

	return fmt.Sprintf("%x", h.Sum(nil))
}

// WaitForAnimation waits for a specific animation to complete
// WHY: Sometimes tests need to wait for a specific component's animation
func (vt *VisualTest) WaitForAnimation(description string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)

	for time.Now().Before(deadline) {
		diag := vt.app.GetEventDiagnostics()

		if !diag.PendingVisualUpdates {
			// No animations pending
			return nil
		}

		// Wait intelligently based on next update time
		waitTime := time.Until(diag.NextVisualUpdateTime)
		if waitTime > 0 {
			sleepTime := waitTime + 5*time.Millisecond
			if sleepTime > timeout {
				sleepTime = timeout
			}
			time.Sleep(sleepTime)
		} else {
			time.Sleep(5 * time.Millisecond)
		}
	}

	return fmt.Errorf("timeout waiting for animation '%s'", description)
}

// AssertEventQueueEmpty verifies no events are pending
// WHY: Tests may want to verify clean state between operations
func (vt *VisualTest) AssertEventQueueEmpty() {
	diag := vt.app.GetEventDiagnostics()
	if diag.EventQueueDepth > 0 {
		vt.t.Errorf("Expected empty event queue, found %d events", diag.EventQueueDepth)
	}
}

// AssertNoAnimationsPending verifies no animations are running
// WHY: Tests may want to ensure all visual updates complete
func (vt *VisualTest) AssertNoAnimationsPending() {
	diag := vt.app.GetEventDiagnostics()
	if diag.PendingVisualUpdates {
		vt.t.Errorf("Expected no animations, found %d pending updates", diag.VisualUpdateCount)
	}
}