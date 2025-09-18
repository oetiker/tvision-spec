package tvision

import (
    "fmt"
    "testing"
)

func TestDebugCapture(t *testing.T) {
    progCore := &TProgramCore{
        captureStack: NewTCaptureStack(nil),
    }
    prog := &TProgram{TProgramCore: progCore}
    
    fmt.Printf("prog: %+v\n", prog)
    fmt.Printf("progCore: %+v\n", progCore) 
    fmt.Printf("Stack: %+v\n", prog.captureStack)
    
    view1 := NewMockCaptureView("view1", true)
    prog.PushCapture(view1)
    
    peek := prog.PeekCapture()
    fmt.Printf("After push, peek: %+v\n", peek)
    fmt.Printf("Is same? %v\n", peek == view1)
}
