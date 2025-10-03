# TVision Shadow Rendering Architecture

## Overview

TVision's shadow rendering system is elegantly integrated into its visibility/clipping system. Shadows work through **attribute modification only** - they darken existing content by replacing color attributes while preserving characters.

## Key Concepts

### 1. Shadow Mechanism
- **Not special characters** - shadows modify only color/attribute bytes
- **Shadow region**: Extends from view by `shadowSize` (typically 2 chars right, 1 down)
- **Attribute replacement**: Uses `shadowAttr` (0x08 = dark gray on black)
- **Character preservation**: Text content remains unchanged, only appearance modified

### 2. Hierarchical Buffer System

```
Direct Video Memory (DOS: 0xB800:0000)
    ↑
Screen Buffer (TScreen::screenBuffer - allocated at startup)
    ↑
Group Buffers (optional per TGroup with ofBuffered flag)
    ↑
Views write here
```

**Key insight**: Shadow checking happens during buffer-to-buffer copies, not during video memory updates.

### 3. Unified Visibility and Shadow Checking

The crucial architectural insight: **Shadow checking piggybacks on required visibility checking**.

When a view writes a cell, the system must traverse front views to check:
1. **Visibility**: Is this cell occluded by a view in front?
2. **Shadow**: Is this cell in the shadow of a front view?

Both checks happen in the **same z-order traversal**:

```cpp
// Conceptual algorithm (simplified from tvwrite.cpp L20())
for each view in front of current view {
    if (view overlaps this position)
        -> Skip write (cell is occluded)
    else if (view.sfShadow && shadow_region overlaps position)
        -> Write with shadowAttr instead of normal attr
}
```

### 4. Why This Design is Efficient

#### Common Misconception
"Checking every front view for shadows is expensive"

#### Reality
- **Z-order traversal is mandatory** for overlapping windows (clipping/visibility)
- **Shadow checking adds minimal cost** - just an additional bounds check
- **The traversal was already required** - shadows essentially get it for free

#### The Real Cost Structure
- **Without shadows**: O(n) traversal per cell for visibility
- **With shadows**: O(n) traversal per cell for visibility + shadow (same traversal!)
- **Additional cost**: Nearly zero (just extra rectangle intersection test)

### 5. Write-Once Architecture

Each cell gets its **final appearance on first write**:
- Correct visibility (not drawn if occluded)
- Correct shadow state (darkened if in shadow)
- No post-processing passes needed
- No shadow maps or additional buffers required

### 6. Advantages of This Design

1. **Memory efficient**: No shadow buffers or shadow maps needed
2. **Single-pass rendering**: Each cell written once with final appearance
3. **Encapsulation preserved**: Views don't know about other views
4. **Partial updates supported**: Can update single characters efficiently
5. **Architecturally simple**: Shadow system reuses existing clipping infrastructure

### 7. Historical Context

In the DOS era:
- **Memory was precious** (640KB limit)
- **Screen buffers were small** (80×25 = 2000 cells)
- **Window count was limited** (5-10 windows typical)
- **CPU cycles were cheaper** than memory

The design trades CPU cycles (z-order traversal) for memory efficiency (no shadow buffers).

## Implementation Details

### Shadow Configuration
- `shadowSize`: Global TPoint {2, 1} - shadow dimensions
- `shadowAttr`: Global uchar 0x08 - shadow color attribute
- `sfShadow`: State flag 0x008 - enables shadow for a view

### Key Functions
- `TView::drawShow()`: Initiates shadow drawing if sfShadow set
- `TVWrite::L20()`: Performs unified visibility/shadow checking
- `TVWrite::applyShadow()`: Transforms normal attribute to shadow attribute
- `TVWrite::copyShort()/copyCell()`: Applies shadow during buffer operations

### Platform Variations
- **DOS**: Direct video memory access, immediate attribute application
- **Modern**: Terminal API abstraction, buffered updates

## Critical Insight

The "expensive" O(n) per-cell checking is **not caused by shadows** - it's required for basic window overlap handling. Shadows cleverly reuse this mandatory infrastructure at near-zero additional cost. The unified visibility/shadow checking makes TVision's shadow system remarkably efficient despite initial appearances.

## Implications for Go Port

When implementing shadows in the Go port:
1. **Integrate with clipping system** - don't create separate shadow pass
2. **Modify attributes only** - preserve character data
3. **Check during draw operations** - not as post-processing
4. **Reuse z-order traversal** - shadows should piggyback on visibility checks
5. **No shadow buffers** - maintain TVision's memory-efficient approach