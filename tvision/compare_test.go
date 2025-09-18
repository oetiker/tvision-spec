package tvision

import (
    "fmt"
    "testing"
)

func TestCompareIssue(t *testing.T) {
    progCore := &TProgramCore{
        captureStack: NewTCaptureStack(nil),
    }
    prog := &TProgram{TProgramCore: progCore}
    
    view1 := NewMockCaptureView("view1", true)
    var view2 TView = NewMockCaptureView("view2", true)
    
    prog.PushCapture(view1)
    peek1 := prog.PeekCapture()
    
    fmt.Printf("view1 type: %T\n", view1)
    fmt.Printf("peek1 type: %T\n", peek1)
    fmt.Printf("view1 == peek1: %v\n", view1 == peek1)
    fmt.Printf("peek1 == view1: %v\n", peek1 == view1)
    
    prog.PushCapture(view2)
    peek2 := prog.PeekCapture()
    
    fmt.Printf("\nview2 type: %T\n", view2)
    fmt.Printf("peek2 type: %T\n", peek2) 
    fmt.Printf("view2 == peek2: %v\n", view2 == peek2)
}
