package main

import (
	"fmt"
	"runtime"
	"time"

	"github.com/oetiker/tvision-go/tvision"
)

// THeapView displays memory usage statistics
type THeapView struct {
	tvision.TViewCore
	oldMem  uint64
	newMem  uint64
	heapStr string
}

// NewTHeapView creates a new heap view
func NewTHeapView(bounds tvision.TRect) *THeapView {
	h := &THeapView{
		TViewCore: tvision.NewTViewCore(bounds),
		oldMem:    0,
		heapStr:   "",
	}
	h.newMem = h.heapSize()
	return h
}

// heapSize returns current heap size and formats the display string
func (h *THeapView) heapSize() uint64 {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	// Use Alloc (bytes allocated and still in use)
	total := m.Alloc
	h.heapStr = fmt.Sprintf("%12d", total)
	return total
}

// Update checks if memory changed and redraws if needed
func (h *THeapView) Update() {
	h.newMem = h.heapSize()
	if h.newMem != h.oldMem {
		h.oldMem = h.newMem
		h.DrawView()
	}
}

// Draw implements custom drawing
func (h *THeapView) Draw() {
	size := h.GetBounds().Size()
	color := tvision.GetThemeColor(tvision.ThemeStaticText)

	buf := tvision.NewTDrawBuffer(size.X)
	buf.MoveChar(0, ' ', color, size.X)
	buf.MoveStr(0, h.heapStr, color)
	h.WriteBuf(0, 0, size.X, 1, buf)
}

// TClockView displays the current time
type TClockView struct {
	tvision.TViewCore
	lastTime string
	curTime  string
}

// NewTClockView creates a new clock view
func NewTClockView(bounds tvision.TRect) *TClockView {
	c := &TClockView{
		TViewCore: tvision.NewTViewCore(bounds),
		lastTime:  "        ",
		curTime:   "        ",
	}
	return c
}

// Update checks if time changed and redraws if needed
func (c *TClockView) Update() {
	now := time.Now()
	c.curTime = now.Format("15:04:05")

	if c.lastTime != c.curTime {
		c.DrawView()
		c.lastTime = c.curTime
	}
}

// Draw implements custom drawing
func (c *TClockView) Draw() {
	size := c.GetBounds().Size()
	color := tvision.GetThemeColor(tvision.ThemeStaticText)

	buf := tvision.NewTDrawBuffer(size.X)
	buf.MoveChar(0, ' ', color, size.X)
	buf.MoveStr(0, c.curTime, color)
	c.WriteBuf(0, 0, size.X, 1, buf)
}
