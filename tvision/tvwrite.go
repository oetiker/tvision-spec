// Package tvision - tvwrite.go
// This file implements the write path for views with integrated shadow and occlusion detection.
// It is a direct port of the C++ tvwrite.cpp from TurboVision.
//
// The write path intercepts all view write operations and checks for:
// - Occlusion by views in front (z-order)
// - Shadow regions cast by views with SfShadow flag
//
// This allows shadows to be rendered automatically without explicit drawing calls.

package tvision

// TVWrite manages a write operation with shadow/occlusion tracking
// This is a Go port of the C++ TVWrite class from tvwrite.cpp
type TVWrite struct {
	// C++ struct members (line 33-36 in tvwrite.cpp)
	X, Y        int  // short X, Y
	Count       int  // short Count
	WOffset     int  // int wOffset (note: was short in declaration but used as int)
	Buffer      *TDrawBuffer  // const void _FAR *Buffer
	Target      TView         // TView *Target
	edx, esi    int           // int edx, esi (registers used for shadow depth and boundaries)

	// Additional Go fields
	Owner       TView         // Owner/parent of the target view
	OriginalTarget TView      // The original view that initiated the write
}

// WriteView is the entry point for writing a view's buffer
// This matches the C++ writeView function from tvwrite.cpp (public API)
// C++ signature: void TView::writeView(short x, short y, short count, const void *buffer)
func WriteView(x, y, count int, buffer *TDrawBuffer, target TView) {
	LogDebug("WriteView: Called for %T at (%d,%d) count=%d", target, x, y, count)
	if buffer == nil || count <= 0 {
		return
	}

	tw := &TVWrite{
		// Initial values will be set in L0
		X:       x,
		Y:       y,
		Count:   count,
		Buffer:  buffer,
		Target:  target,
		Owner:   target.GetOwner(),
		OriginalTarget: target,
	}

	tw.L0()
}

// L0 performs initial setup and validation
// Corresponds to L0 label in tvwrite.cpp (lines 99-114)
func (tw *TVWrite) L0() {
	// C++ lines 101-103: X = x; Y = y; Count = count; Buffer = b;
	//                    wOffset = X;
	//                    Count += X;
	// (X, Y, Count, Buffer already set in constructor)
	tw.WOffset = tw.X
	tw.Count += tw.X
	// edx = 0 (already set in constructor)

	// C++ line 105: if (0 <= Y && Y < dest->size.y)
	targetBounds := tw.Target.GetBounds()
	targetSize := targetBounds.Size()
	if 0 <= tw.Y && tw.Y < targetSize.Y {
		// C++ lines 107-108: if (X < 0) X = 0
		if tw.X < 0 {
			tw.X = 0
		}
		// C++ lines 109-110: if (Count > dest->size.x) Count = dest->size.x
		if tw.Count > targetSize.X {
			tw.Count = targetSize.X
		}
		// C++ lines 111-112: if (X < Count) L10(dest)
		if tw.X < tw.Count {
			tw.L10()
		}
	}
}

// L10 checks visibility and transforms to owner coordinates
// Corresponds to L10 label in tvwrite.cpp (lines 116-136)
func (tw *TVWrite) L10() {
	LogDebug("L10: Called with Target=%T, Owner=%T", tw.Target, tw.Owner)

	// Check if target is visible
	if !tw.Target.GetState(SfVisible) {
		LogDebug("L10: Target not visible, returning")
		return
	}

	// If no owner, we're at the root - write directly
	if tw.Owner == nil {
		tw.L50(nil)
		return
	}

	// Transform to owner coordinates (C++ lines 122-125)
	origin := tw.Target.GetOrigin()
	tw.Y += origin.Y
	tw.X += origin.X
	tw.Count += origin.X
	tw.WOffset += origin.X
	LogDebug("L10: After transform: X=%d, Y=%d, Count=%d, WOffset=%d (added origin %v)",
		tw.X, tw.Y, tw.Count, tw.WOffset, origin)

	// Check against owner's clip rect
	ownerClip := tw.Owner.GetClipRect()
	LogDebug("L10: Owner clip rect: %v", ownerClip)
	if tw.Y < ownerClip.A.Y || tw.Y >= ownerClip.B.Y {
		LogDebug("L10: Y=%d outside owner clip Y range [%d,%d), returning", tw.Y, ownerClip.A.Y, ownerClip.B.Y)
		return
	}

	// C++ lines 128-131: Clip to owner's clip rect
	// C++ line 128-129: if (X < owner->clip.a.x) X = owner->clip.a.x
	if tw.X < ownerClip.A.X {
		tw.X = ownerClip.A.X
	}
	// C++ line 130-131: if (Count > owner->clip.b.x) Count = owner->clip.b.x
	if tw.Count > ownerClip.B.X {
		tw.Count = ownerClip.B.X
	}

	// C++ line 132: if (X < Count) L20(owner->last)
	if tw.X >= tw.Count {
		return
	}

	// Start z-order traversal from owner.last (C++ line 140: L20(owner->last))
	// C++ ALWAYS calls L20(owner->last) if owner is a group, no special cases!
	if group, ok := tw.Owner.(TGroup); ok {
		last := group.Last()
		first := group.First()
		LogDebug("L10: Owner is group %T, last=%T, first=%T", tw.Owner, last, first)

		// Debug: Print the circular list structure
		if last != nil {
			LogDebug("L10: Circular list traversal from last:")
			current := last
			count := 0
			for {
				next := current.GetNext()
				LogDebug("L10:   [%d] %T (current) -> next=%T", count, current, next)
				count++
				if next == last || count > 10 { // Safety limit
					break
				}
				current = next
			}
		}

		LogDebug("L10: Calling L20(owner.Last()=%T)", last)
		tw.L20(last)
	} else {
		// Owner is not a group, write directly
		LogDebug("L10: Owner is not group, calling L50 directly")
		tw.L50(tw.Owner)
	}
}

// L20 performs z-order traversal and shadow detection
// This is the heart of the shadow system!
// Corresponds to L20 label in tvwrite.cpp (lines 138-192)
//
// CRITICAL: The parameter 'dest' corresponds to C++ line 138 parameter.
// C++ does `TView *next = dest->next;` at line 140 and processes 'next'.
// When called with L20(owner->last), it gets next = last->next (= first) and continues.
//
// The traversal processes views from FIRST (back) forward until hitting TARGET.
// Each view potentially casts shadow on our write operation.
//
// C++ Algorithm (register usage):
// - esi: boundary tracking (right edge, shadow boundaries)
// - edx: shadow depth counter
// - X: current write position
// - Count: remaining characters to write
func (tw *TVWrite) L20(dest TView) {
	LogDebug("L20: ENTER dest=%T, Target=%T", dest, tw.Target)

	// C++ line 147: TView *next = dest->next
	next := dest.GetNext()

	LogDebug("L20: dest=%T, next=%T, Target=%T, next==Target: %v", dest, next, tw.Target, next == tw.Target)

	// If next is nil (shouldn't happen in circular list), proceed to write
	if next == nil {
		LogDebug("L20: next is nil, calling L40")
		tw.L40()
		return
	}

	// C++ lines 141-142: if (next == Target) L40(next);
	if next == tw.Target {
		LogDebug("L20: *** FOUND TARGET *** next == Target, calling L40")
		tw.L40()
		return
	}

	destOrigin := dest.GetOrigin()
	nextOrigin := next.GetOrigin()
	targetOrigin := tw.Target.GetOrigin()
	LogDebug("L20: Checking next for occlusion: dest=%T@%v, next=%T@%v, Target=%T@%v", dest, destOrigin, next, nextOrigin, tw.Target, targetOrigin)

	LogDebug("L20: Checking next (%T) for shadows/occlusion against Target (%T)", next, tw.Target)

	// C++ lines 143-191: else block
	bounds := next.GetBounds()
	LogDebug("L20: next=%T bounds=%v", next, bounds)

	// C++ lines 145-146: if ((next->state & sfVisible) && next->origin.y <= Y)
	// The do-while(0) at line 146 only executes if view is visible AND origin.y <= Y
	// Otherwise we skip to line 190 and continue traversal
	if (next.GetState(SfVisible) && bounds.A.Y <= tw.Y) {
		// C++ lines 146-189: do { ... } while (0);
		// The do-while(0) pattern allows 'break' to exit early but still reach line 190
		// In Go, we use a function that can return early, but we MUST call tw.L20(next) after it

		// Flag to track if we should abort traversal entirely (C++ line 162: return from L20)
		shouldAbort := false

		processView := func() {
			// C++ line 147: esi = next->origin.y + next->size.y
			tw.esi = bounds.B.Y

			// C++ line 148: if (Y < esi)
			if tw.Y < tw.esi {
				// Y is within view body - handle occlusion
				// C++ line 150: esi = next->origin.x
				tw.esi = bounds.A.X

				// C++ lines 151-156: if (X < esi)
				if tw.X < tw.esi {
					if tw.Count > tw.esi {
						// Part of our write extends past left edge - recurse
						tw.L30(next)
					} else {
						// Our write ends before the view - done (C++ line 155: break)
						return
					}
				}

				// C++ line 157: esi += next->size.x
				// In C++, esi was set to origin.x at line 150, so esi += size.x gives origin.x + size.x
				// In Go, bounds.B.X already IS origin.x + size.x, so just set it directly
				tw.esi = bounds.B.X
				LogDebug("L20: Set esi to right edge: esi=%d (bounds.B.X=%d)", tw.esi, bounds.B.X)

				// C++ lines 158-163: if (X < esi)
				// Check if our write intersects the view body
				// This is NOT backwards - we're checking views IN FRONT of target (per C++ analysis)
				LogDebug("L20: Occlusion check: X=%d < esi=%d? %v, Count=%d > esi=%d? %v",
					tw.X, tw.esi, tw.X < tw.esi, tw.Count, tw.esi, tw.Count > tw.esi)
				if tw.X < tw.esi {
					if tw.Count > tw.esi {
						LogDebug("L20: Adjusting X from %d to %d (skipping occluded region)", tw.X, tw.esi)
						tw.X = tw.esi
					} else {
						LogDebug("L20: Complete occlusion! X=%d Count=%d esi=%d - ABORTING", tw.X, tw.Count, tw.esi)
						shouldAbort = true
						return
					}
				}

				// C++ lines 164-166: if ((next->state & sfShadow) && next->origin.y + shadowSize.y <= Y)
				LogDebug("L20: Checking shadow: hasShadow=%v, shadowRow=%v, Y=%d",
					next.GetState(SfShadow), bounds.A.Y+ShadowSize.Y <= tw.Y, tw.Y)
				if next.GetState(SfShadow) && bounds.A.Y+ShadowSize.Y <= tw.Y {
					// Y is at or below the shadow start row - extend right boundary
					// C++ line 165: esi += shadowSize.x
					LogDebug("L20: View has shadow, extending esi by shadowSize.x=%d", ShadowSize.X)
					tw.esi += ShadowSize.X
				} else {
					// No right shadow extension - done (C++ line 166: break)
					LogDebug("L20: No shadow or not in shadow row, breaking from processView")
					return
				}
			} else if next.GetState(SfShadow) && tw.Y < tw.esi+ShadowSize.Y {
				// C++ lines 168-178: Y is in the BOTTOM shadow area
				// BELOW shadow geometry: X=[origin.x + shadowSize.x, origin.x + size.x + shadowSize.x)
				// This includes the bottom-right corner

				// C++ line 170: esi = next->origin.x + shadowSize.x (START of BELOW shadow)
				tw.esi = bounds.A.X + ShadowSize.X

				// C++ lines 171-176: if (X < esi)
				if tw.X < tw.esi {
					if tw.Count > tw.esi {
						// Write extends past shadow start - recurse
						tw.L30(next)
					} else {
						// Write ends before shadow - done (C++ line 175: break)
						return
					}
				}

				// Set esi to END of BELOW shadow: origin.x + size.x + shadowSize.x
				// BELOW shadow spans [origin.x + shadowSize.x, origin.x + size.x + shadowSize.x)
				// This includes the bottom-right corner
				tw.esi = bounds.B.X + ShadowSize.X
			} else {
				// Not in view or shadow area - done (C++ line 179: break)
				return
			}

			// C++ lines 180-188: Common shadow depth tracking
			// C++ line 180: if (X < esi)
			if tw.X < tw.esi {
				// C++ line 182: edx++
				LogDebug("L20: Incrementing edx from %d to %d (X=%d < esi=%d) for view %T", tw.edx, tw.edx+1, tw.X, tw.esi, next)
				tw.edx++

				// C++ lines 183-187: if (Count > esi)
				if tw.Count > tw.esi {
					// Recurse to process shadowed portion
					LogDebug("L20: Recursing via L30 (Count=%d > esi=%d)", tw.Count, tw.esi)
					tw.L30(next)
					// C++ line 186: edx--
					LogDebug("L20: Decrementing edx from %d to %d after L30", tw.edx, tw.edx-1)
					tw.edx--
				} else {
					LogDebug("L20: Shadow depth stays at %d (Count=%d <= esi=%d)", tw.edx, tw.Count, tw.esi)
				}
				// Note: if Count <= esi, shadow depth stays incremented
				// because the entire remaining write is in shadow
			}
		}

		processView()

		// C++ line 162: 'return' from L20 - abort entire traversal
		if shouldAbort {
			return
		}
	}

	// C++ line 190: L20(next) - Continue checking next view in the circular list
	// This is ALWAYS called unless we hit the Target or abort due to complete occlusion
	tw.L20(next)
}

// L30 saves state and continues traversal recursively
// Corresponds to L30 label in tvwrite.cpp (lines 194-206)
func (tw *TVWrite) L30(dest TView) {
	// C++ lines 196-198
	_Target := tw.Target
	_wOffset := tw.WOffset
	_esi := tw.esi
	_edx := tw.edx
	_count := tw.Count
	_y := tw.Y

	// C++ line 199: Count = esi
	tw.Count = tw.esi

	// C++ line 201: L20(dest)
	tw.L20(dest)

	// C++ lines 203-205
	tw.Y = _y
	tw.Count = _count
	tw.edx = _edx
	tw.esi = _esi
	tw.WOffset = _wOffset
	tw.Target = _Target

	// C++ line 205: X = esi
	tw.X = tw.esi
}

// L40 routes to appropriate buffer write
// Corresponds to L40 label in tvwrite.cpp (lines 208-228)
// C++ signature: void TVWrite::L40( TView *dest ) noexcept
// C++ is called from L20 with: L40(next) where next == Target
func (tw *TVWrite) L40() {
	LogDebug("L40: Called with Count=%d, Target=%T", tw.Count, tw.Target)
	if tw.Count <= 0 {
		LogDebug("L40: Count <= 0, returning")
		return
	}

	// C++ line 210: TGroup *owner = dest->owner;
	// In C++, dest is the parameter (Target view), get its owner
	owner := tw.Target.GetOwner()

	if owner == nil {
		// No owner - shouldn't happen in normal flow but handle it
		LogDebug("L40: Target has no owner, cannot proceed")
		return
	}

	// C++ lines 211-224: if (owner->buffer) { ... L50(owner); ... }
	group, ok := owner.(TGroup)
	if !ok {
		// Owner is not a group - shouldn't happen
		LogDebug("L40: Owner is not a TGroup (%T)", owner)
		return
	}

	buffer := group.GetBuffer()
	if buffer != nil {
		// Write to group's buffer
		LogDebug("L40: Owner has buffer, calling L50(%T) to write to buffer", owner)
		tw.L50(owner)
	}

	// C++ lines 226-227: if (owner->lockFlag == 0) L10(owner);
	// CRITICAL: This recurses UP the view hierarchy after writing to buffer
	// When C++ calls L10(owner), it makes owner the new 'dest' parameter in L10
	// In L10, it will do: Target = dest, owner = dest->owner
	// So we need to move Target up one level to match
	if !group.IsLocked() {
		LogDebug("L40: Owner not locked, recursing up via L10(%T). Old Target=%T, Owner %T -> %T, coords=(%d,%d)",
			owner, tw.Target, tw.Owner, owner.GetOwner(), tw.X, tw.Y)
		// IMPORTANT: Keep original Target, just update Owner to move up hierarchy
		// This way L20 sibling checks know which view is writing and can skip views behind it
		// Update: Target = owner (what C++ L10 does), Owner = owner's owner
		oldTarget := tw.Target
		tw.Target = owner
		tw.Owner = owner.GetOwner()
		LogDebug("L40: Set Target=%T (was %T), Owner=%T, about to call L10()", tw.Target, oldTarget, tw.Owner)
		tw.L10()
		LogDebug("L40: Returned from L10(), Target=%T, Owner=%T", tw.Target, tw.Owner)
	}
}

// L50 performs the actual buffer write with shadow application
// Corresponds to L50 label in tvwrite.cpp (lines 230-256)
func (tw *TVWrite) L50(dest TView) {
	LogDebug("L50: ENTER dest=%T, Target=%T, X=%d, Y=%d, Count=%d, edx=%d", dest, tw.Target, tw.X, tw.Y, tw.Count, tw.edx)
	LogDebug("L50: Writing %d cells at (%d,%d) for %T, dest=%T, edx=%d",
		tw.Count, tw.X, tw.Y, tw.Target, dest, tw.edx)
	if tw.Count <= 0 {
		return
	}

	// Get buffer data
	bufferData := tw.Buffer.GetData()

	// C++ lines 232/234/245/250/304-312:
	// dst = &owner->buffer[Y*owner->size.x + X]
	// src = &Buffer[X - wOffset]
	// loop: for (i = 0; i < Count - X; ++i)
	//   copy src[i] to dst[i]
	numCells := tw.Count - tw.X
	for i := 0; i < numCells; i++ {
		// Get the cell from buffer
		// C++ uses: Buffer[X - wOffset + i]
		bufIdx := tw.X - tw.WOffset + i
		if bufIdx < 0 || bufIdx >= len(bufferData) {
			continue
		}
		cell := bufferData[bufIdx]

		// Apply shadow if we're in a shadow region
		// C++ line 266-275: if (edx == 0) ... else ...
		if tw.edx > 0 {
			// Check if already shadowed
			if cell.Attr.Style&StyleNoShadow == 0 {
				// Apply shadow attribute using the theme-based approach
				shadowColor := GetThemeColor(ThemeWindowShadow)
				if i == 0 {
					LogDebug("L50: Applying shadow (edx=%d) at cell (%d,%d) ch='%c'", tw.edx, tw.X+i, tw.Y, cell.Ch)
				}
				cell.Attr = ApplyShadow(cell.Attr, shadowColor)
			}
		} else {
			if i == 0 {
				LogDebug("L50: NO shadow (edx=%d) at cell (%d,%d) ch='%c'", tw.edx, tw.X+i, tw.Y, cell.Ch)
			}
		}

		// Write the cell
		if dest == nil {
			// Write to screen
			app := GetApplication(tw.Target)
			if app != nil && app.GetScreen() != nil {
				globalPos := TPoint{X: tw.X + i, Y: tw.Y}
				if i == 0 && tw.Y == 0 { // Log first cell
					LogDebug("L50: Writing to screen at (%d,%d), ch='%c'", globalPos.X, globalPos.Y, cell.Ch)
				}
				app.GetScreen().SetCell(globalPos.X, globalPos.Y, cell.Ch, cell.Attr)
			}
		} else if group, ok := dest.(TGroup); ok {
			// Check if group has a buffer
			buffer := group.GetBuffer()
			if buffer != nil {
				// Write to group's buffer
				destBounds := dest.GetBounds()
				destSize := destBounds.Size()
				if tw.Y >= 0 && tw.Y < destSize.Y {
					idx := tw.Y*destSize.X + tw.X + i
					if idx >= 0 && idx < len(buffer) {
						if i == 0 { // Log first cell write of each call
							LogDebug("L50: Writing to buffer[%d] (x=%d,y=%d,i=%d), ch='%c', bufLen=%d",
								idx, tw.X, tw.Y, i, cell.Ch, len(buffer))
						}
						buffer[idx] = TScreenCell{Ch: cell.Ch, Attr: cell.Attr}
					} else {
						LogDebug("L50: ERROR - Buffer index %d out of range [0,%d)", idx, len(buffer))
					}
				} else {
					LogDebug("L50: ERROR - Y coordinate %d out of range [0,%d)", tw.Y, destSize.Y)
				}
			} else {
				// No buffer - this shouldn't happen in L50
				// We should have recursed up in L40 already
				LogDebug("L50: WARNING - Group %T has no buffer, writing to screen instead", dest)
				// Fall back to writing to screen
				app := GetApplication(tw.Target)
				if app != nil && app.GetScreen() != nil {
					globalPos := TPoint{X: tw.X + i, Y: tw.Y}
					app.GetScreen().SetCell(globalPos.X, globalPos.Y, cell.Ch, cell.Attr)
				}
			}
		}
	}
}

// Helper function to get TGroup interface if the view implements it
func getGroupInterface(v TView) TGroup {
	if group, ok := v.(TGroup); ok {
		return group
	}
	return nil
}