# TScrollBar Analysis

## Overview
TScrollBar represents a scroll bar control providing visual feedback and user interaction for scrollable content. It supports both horizontal and vertical orientations with full mouse and keyboard interaction.

## Architecture Comparison

### Go Implementation
- **Base**: Embeds `TViewCore` (value embedding)
- **Structure**: Complete implementation with drawing and event handling
- **Memory**: Value-based with automatic orientation detection
- **Interface**: Method-based with direct value access

### C++ Implementation
- **Base**: Inherits from `TView`
- **Structure**: Traditional widget with template-based character rendering
- **Memory**: Pointer-based with static character arrays
- **Interface**: Virtual methods with palette-based coloring

## Key Features Analysis

### 1. Scroll State Management

#### Go Implementation
```go
type TScrollBar struct {
    TViewCore  // Value embedding
    Value    int     // Current scroll position
    Min      int     // Minimum value
    Max      int     // Maximum value
    PgStep   int     // Page step size
    ArStep   int     // Arrow step size
    pressed  int     // Part being pressed (-1 if none)
}
```

**Characteristics:**
- **Value/Min/Max**: Direct integer fields for scroll range
- **PgStep/ArStep**: Separate step sizes for different operations
- **pressed**: Tracks which part is currently pressed for auto-repeat
- **Simple State**: Minimal state for maximum efficiency

#### C++ Implementation
```cpp
class TScrollBar : public TView {
public:
    int value;
    TScrollChars chars;
    int minVal;
    int maxVal;
    int pgStep;
    int arStep;
private:
    static TScrollChars _NEAR vChars;
    static TScrollChars _NEAR hChars;
};
```

**Characteristics:**
- **Public Value**: Direct access to scroll position
- **Character Arrays**: Static templates for drawing characters
- **Separate Arrays**: Different character sets for vertical/horizontal
- **Traditional Fields**: Similar numeric fields with different naming

### 2. Drawing and Visualization

#### Go Implementation
```go
func (sb *TScrollBar) DrawScrollBar() {
    size := sb.bounds.Size()
    if size.X == 1 {
        sb.drawVertical()
    } else if size.Y == 1 {
        sb.drawHorizontal()
    }
}

func (sb *TScrollBar) drawVertical() {
    // Get colors from theme
    pageColor := GetThemeColor(ThemeScrollbarPage)
    controlsColor := GetThemeColor(ThemeScrollbarControls)
    indicatorColor := GetThemeColor(ThemeScrollbarIndicator)

    // Get characters from theme
    chars := GetCurrentTheme().Chars.ScrollbarVertical

    // Draw components: arrows, page areas, indicator
    // ... detailed drawing logic ...
}
```

**Features:**
- **Theme Integration**: Uses theme system for colors and characters
- **Orientation Detection**: Runtime detection based on dimensions
- **Component Drawing**: Separate handling of arrows, pages, indicator
- **Inactive State**: Special rendering when nothing to scroll
- **Buffer-based**: Uses TDrawBuffer for efficient rendering

#### C++ Implementation
```go
void TScrollBar::draw() {
    drawPos(getPos());
}

void TScrollBar::drawPos( int pos ) noexcept {
    TDrawBuffer b;
    int s = getSize() - 1;
    b.moveChar( 0, chars[0], getColor(2), 1 );
    if( maxVal == minVal )
        b.moveChar( 1, chars[4], getColor(1), s-1 );
    else {
        b.moveChar( 1, chars[2], getColor(1), s-1 );
        b.moveChar( pos, chars[3], getColor(3), 1 );
    }
    b.moveChar( s, chars[1], getColor(2), 1 );
    writeBuf( 0, 0, size.x, size.y, b );
}
```

**Features:**
- **Palette-based**: Uses palette system for color management
- **Character Templates**: Static character arrays for consistent rendering
- **Single Buffer**: One buffer for entire scrollbar
- **Position-based**: Draws directly at calculated indicator position
- **Inactive Handling**: Different character for inactive state

### 3. Mouse Interaction

#### Go Implementation
```go
func (sb *TScrollBar) handleMouseDown(event *TEvent) bool {
    mouse := MakeLocal(event.Mouse.Where, sb.origin)
    part := sb.getPartCode(mouse, sb.getSize())

    if part != -1 {
        switch part {
        case SbUpArrow, SbDownArrow, SbLeftArrow, SbRightArrow:
            sb.pressed = part
            step := sb.scrollStep(part)
            sb.SetValue(sb.Value + step)

        case SbPageUp, SbPageDown, SbPageLeft, SbPageRight:
            sb.jumpToMouse(mouse)

        case SbIndicator:
            sb.pressed = part
        }
        ClearEvent(event)
        return true
    }
    return false
}
```

**Features:**
- **Part Detection**: Sophisticated hit testing for different regions
- **Auto-repeat**: Tracks pressed state for continuous scrolling
- **Page Jumping**: Click-to-position functionality
- **Drag Support**: Indicator dragging with mouse move tracking
- **Event Management**: Proper event clearing and propagation

#### C++ Implementation
```cpp
void TScrollBar::handleEvent( TEvent& event ) {
    switch( event.what ) {
        case evMouseDown:
            message(owner, evBroadcast, cmScrollBarClicked,this);
            mouse = makeLocal( event.mouse.where );
            // ... setup tracking variables ...
            clickPart = getPartCode();
            switch( clickPart ) {
                case sbLeftArrow:
                case sbRightArrow:
                case sbUpArrow:
                case sbDownArrow:
                    do {
                        mouse = makeLocal( event.mouse.where );
                        if( getPartCode() == clickPart )
                            setValue(value + scrollStep(clickPart) );
                    } while( mouseEvent(event, evMouseAuto) );
                    break;
                default:
                    // Handle dragging
                    do {
                        mouse = makeLocal( event.mouse.where );
                        // ... calculate position ...
                        setValue( /* calculated value */ );
                        drawPos(p);
                    } while( mouseEvent(event, evMouseMove) );
                    break;
            }
            break;
    }
}
```

**Features:**
- **Event Loop**: Blocking loops for mouse tracking
- **Owner Notification**: Broadcasts click events to owner
- **Auto-repeat**: Built-in mouseEvent tracking for arrows
- **Live Dragging**: Real-time updates during indicator drag
- **Direct Drawing**: Immediate visual feedback during interaction

### 4. Mouse Wheel Support

#### Go Implementation
```go
func (sb *TScrollBar) handleMouseWheel(event *TEvent) bool {
    if !sb.GetState(SfVisible) {
        return false
    }

    step := 0
    size := sb.bounds.Size()
    if size.X == 1 {
        // Vertical scrollbar
        if event.Mouse.Wheel == MwUp {
            step = -sb.ArStep
        } else if event.Mouse.Wheel == MwDown {
            step = sb.ArStep
        }
    } else {
        // Horizontal scrollbar
        if event.Mouse.Wheel == MwLeft {
            step = -sb.ArStep
        } else if event.Mouse.Wheel == MwRight {
            step = sb.ArStep
        }
    }

    if step != 0 {
        // Send notification and multiply by 3 like C++
        sb.SetValue(sb.Value + 3*step)
        ClearEvent(event)
        return true
    }
    return false
}
```

**Features:**
- **Orientation Aware**: Different wheel directions for H/V scrollbars
- **Visibility Check**: Only handles when scrollbar is visible
- **Acceleration**: 3x multiplier for wheel events (matches C++)
- **Owner Notification**: Sends click notification before scrolling

#### C++ Implementation
```cpp
case evMouseWheel:
    if (state & sfVisible) {
        if( size.x == 1 )
            switch ( event.mouse.wheel ) {
                case mwUp: step = -arStep; break;
                case mwDown: step = arStep; break;
            }
        else
            switch ( event.mouse.wheel ) {
                case mwLeft: step = -arStep; break;
                case mwRight: step = arStep; break;
            }
    }
    if( step ) {
        message(owner, evBroadcast, cmScrollBarClicked, this);
        setValue(value + 3*step);
        clearEvent(event);
    }
    break;
```

**Features:**
- **Same Orientation Logic**: Identical orientation-based wheel handling
- **3x Acceleration**: Consistent wheel speed multiplier
- **Owner Notification**: Same message broadcast pattern
- **Visibility Check**: Identical visibility state checking

### 5. Keyboard Support

#### Go Implementation
```go
func (sb *TScrollBar) handleKeyDown(event *TEvent) bool {
    if !sb.GetState(SfFocused) {
        return false
    }

    size := sb.bounds.Size()
    if size.X == 1 {
        // Vertical scroll bar
        switch event.KeyDown.KeyCode {
        case KbUp:
            sb.SetValue(sb.Value - sb.ArStep)
        case KbDown:
            sb.SetValue(sb.Value + sb.ArStep)
        case KbPgUp:
            sb.SetValue(sb.Value - sb.PgStep)
        case KbPgDn:
            sb.SetValue(sb.Value + sb.PgStep)
        case KbHome:
            sb.SetValue(sb.Min)
        case KbEnd:
            sb.SetValue(sb.Max)
        }
    } else {
        // Horizontal scroll bar - similar logic
    }
}
```

**Features:**
- **Focus Required**: Only handles keys when focused
- **Orientation Aware**: Different key mappings for H/V scrollbars
- **Standard Keys**: Arrow, page, home/end support
- **Step-based**: Uses configured step sizes

#### C++ Implementation
```cpp
case evKeyDown:
    if( (state & sfVisible) != 0 ) {
        clickPart = sbIndicator;
        if( size.y == 1 )  // Horizontal
            switch( ctrlToArrow(event.keyDown.keyCode) ) {
                case kbLeft: clickPart = sbLeftArrow; break;
                case kbRight: clickPart = sbRightArrow; break;
                // ... more mappings ...
            }
        else  // Vertical
            switch( ctrlToArrow(event.keyDown.keyCode) ) {
                case kbUp: clickPart = sbUpArrow; break;
                case kbDown: clickPart = sbDownArrow; break;
                // ... more mappings ...
            }
        message(owner,evBroadcast,cmScrollBarClicked,this);
        if( clickPart != sbIndicator )
            i = value + scrollStep(clickPart);
        setValue(i);
    }
```

**Features:**
- **Visible Required**: Checks visibility instead of focus
- **Part-based**: Maps keys to scrollbar parts for consistent behavior
- **Ctrl Variants**: Additional Ctrl+key combinations for pages
- **Owner Notification**: Same click notification pattern

### 6. Position Calculation

#### Go Implementation
```go
func (sb *TScrollBar) getPos() int {
    size := sb.getSize()
    r := sb.Max - sb.Min
    if r == 0 {
        return 1
    }

    // Match C++ rounding: add r/2 before division
    pos := ((sb.Value - sb.Min) * (size - 3) + r/2) / r + 1

    if pos < 1 {
        pos = 1
    }
    if pos > size-2 {
        pos = size - 2
    }
    return pos
}
```

**Features:**
- **Rounding Compatible**: Matches C++ rounding behavior exactly
- **Range Mapping**: Maps value range to available indicator space
- **Boundary Checking**: Ensures indicator stays within valid area
- **Division by Zero**: Safe handling of empty ranges

#### C++ Implementation
```cpp
int TScrollBar::getPos() noexcept {
    int r = maxVal - minVal;
    if( r == 0 )
        return 1;
    else
        return int(( ((long(value - minVal) * (getSize() - 3)) + (r >> 1)) / r) + 1);
}
```

**Features:**
- **Long Arithmetic**: Uses long to prevent overflow
- **Bit Shift Rounding**: r >> 1 equivalent to r/2
- **Same Logic**: Identical mathematical formula
- **Same Boundary**: Returns 1 for empty ranges

## Key Differences

### 1. Drawing Architecture
- **Go**: Theme-based colors and characters, runtime orientation detection
- **C++**: Palette-based colors, static character arrays, compile-time setup

### 2. Event Handling Pattern
- **Go**: Method dispatch with return values and explicit event clearing
- **C++**: Blocking event loops with direct mouse tracking

### 3. State Management
- **Go**: Simple pressed state tracking, separate auto-repeat handling
- **C++**: Integrated tracking with mouseEvent() blocking calls

### 4. Owner Communication
- **Go**: Event broadcasting through HandleEvent calls
- **C++**: Direct message() calls to owner

### 5. Focus vs Visibility
- **Go**: Keyboard handling requires focus state
- **C++**: Keyboard handling requires visibility state

## Inconsistencies

### 1. Keyboard Focus Requirements
- **Issue**: Go requires focus, C++ requires visibility for keyboard input
- **Impact**: Different accessibility and usability patterns

### 2. Event Handling Model
- **Issue**: Go uses non-blocking methods, C++ uses blocking loops
- **Impact**: Different responsiveness and integration patterns

### 3. Drawing Update Timing
- **Issue**: Go uses deferred drawing, C++ has immediate updates during drag
- **Impact**: Different visual feedback and performance characteristics

### 4. Character Set Management
- **Issue**: Go uses theme system, C++ uses static arrays
- **Impact**: Different customization capabilities

## Recommendations

### 1. Standardize Focus Model
- Decide whether keyboard input should require focus or visibility
- Document the chosen behavior clearly

### 2. Harmonize Event Handling
- Consider adopting consistent blocking vs non-blocking patterns
- Ensure responsive user interaction in both implementations

### 3. Unify Drawing Strategy
- Standardize when immediate vs deferred drawing is used
- Optimize for consistent visual feedback

### 4. Improve Customization
- Consider benefits of theme-based vs static character systems
- Ensure both implementations support adequate customization

### 5. Enhance Accessibility
- Ensure consistent keyboard navigation patterns
- Document accessibility features and requirements