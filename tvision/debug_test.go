package tvision

import (
    "fmt"
    "testing"
)

func TestDebugCapture(t *testing.T) {
    prog := NewTApplication(nil, nil, nil, nil)

    fmt.Printf("prog: %+v\n", prog)
    fmt.Printf("Stack: %+v\n", prog.GetCaptureStack())
    
    view1 := NewMockCaptureView("view1", true)
    prog.PushCapture(view1)
    
    peek := prog.PeekCapture()
    fmt.Printf("After push, peek: %+v\n", peek)
    fmt.Printf("Is same? %v\n", peek == view1)
}
