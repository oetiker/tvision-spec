package tvision

import (
    "fmt"
    "testing"
)

func TestTrace(t *testing.T) {
    progCore := &TProgramCore{
        captureStack: NewTCaptureStack(nil),
    }
    prog := &TProgram{TProgramCore: progCore}
    
    view1 := NewMockCaptureView("view1", true)
    view2 := NewMockCaptureView("view2", true)
    
    fmt.Printf("Before push:\n")
    fmt.Printf("  Stack depth: %d\n", prog.captureStack.Depth())
    
    prog.PushCapture(view1)
    fmt.Printf("After push view1:\n")
    fmt.Printf("  Stack depth: %d\n", prog.captureStack.Depth())
    fmt.Printf("  Peek: %p\n", prog.PeekCapture())
    fmt.Printf("  view1: %p\n", view1)
    
    prog.PushCapture(view2)
    fmt.Printf("After push view2:\n")  
    fmt.Printf("  Stack depth: %d\n", prog.captureStack.Depth())
    fmt.Printf("  Peek: %p\n", prog.PeekCapture())
    fmt.Printf("  view2: %p\n", view2)
    
    // Now pop
    popped := prog.PopCapture()
    fmt.Printf("After pop:\n")
    fmt.Printf("  Stack depth: %d\n", prog.captureStack.Depth())
    fmt.Printf("  Popped: %p\n", popped)
    fmt.Printf("  Peek now: %p\n", prog.PeekCapture())
}
