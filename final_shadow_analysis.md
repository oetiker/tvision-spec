# Final Shadow System Analysis

## The Core Problem

The shadow system itself is correctly implemented. The issue is with how groups without buffers handle drawing.

## The Call Chain Issue

When TFrame writes to TWindow:
1. TFrame calls WriteBuf → writeView → L0 → L10
2. L10: Target=TFrame, Owner=TWindow
3. L10 sees TWindow is a group, calls L20(TWindow.First())
4. TWindow.First() returns TFrame (the only child)
5. L20 finds next == Target (both are TFrame), calls L40
6. L40 sees TWindow has no buffer, recurses up:
   - Saves Target=TFrame
   - Sets Target=TWindow, Owner=TDeskTop
   - Calls L10 again
7. L10: Target=TWindow, Owner=TDeskTop
8. L10 transforms coordinates (adds TWindow origin to TFrame's write position)
9. L10 calls L20(TDeskTop.First())
10. TDeskTop.First() is TBackground
11. L20 traverses TBackground, then TWindow
12. When L20 reaches TWindow (which is now the Target), it should call L40
13. L40 should see TDeskTop has a buffer and write to it

## The Verification

This chain actually seems correct! The issue might be elsewhere. Let me check if the window content is actually making it to the desktop buffer but just not being rendered to screen.

The real issue might be in the buffer flush from TDeskTop to TApplication/Screen.