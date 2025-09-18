# TMessageBox Component Analysis

## Overview

The TMessageBox component provides modal dialog boxes for user interaction including information display, warnings, errors, and confirmation dialogs.

## Go Implementation Analysis

**File**: `/scratch/oetiker/tvision-spec/tvision/tmessagebox.go`

### Structure
```go
type TMessageBox struct {
    *TDialog
}
```

### Key Features

1. **Dialog Construction**:
   - Automatic sizing based on message content
   - Centering on screen with fallback dimensions (80x25)
   - Dynamic height calculation based on line count
   - Width constraints (30-60 characters)

2. **Message Types** (incomplete constants):
   - `MfWarning`, `MfError`, `MfInformation`, `MfConfirmation` constants referenced but not defined
   - Title mapping based on message type

3. **Button Support**:
   - `MfOkButton`, `MfCancelButton`, `MfYesButton`, `MfNoButton`
   - Only `MfOkButton` and `MfOkCancel` constants are defined
   - Automatic centering of button layout
   - Default button selection

4. **Modal Execution**:
   - Uses `ProgramInstance.ExecuteDialog()` with result channel
   - Asynchronous execution pattern

5. **Helper Functions**:
   - `ErrorBox()`, `WarningBox()`, `InfoBox()`
   - `ConfirmBox()`, `YesNoBox()`, `YesNoCancelBox()`

### Issues Identified

1. **Missing Constants**: Several message flags referenced but not defined
2. **Incomplete Button Support**: `MfYesNoCancel` constant referenced but not defined
3. **Fixed Screen Size**: Fallback to 80x25 when Screen is nil

## C++ Implementation Analysis

**Files**:
- `/scratch/oetiker/tvision-spec/cpp-source/include/tvision/msgbox.h`
- `/scratch/oetiker/tvision-spec/cpp-source/source/tvision/msgbox.cpp`

### Structure
- Function-based API (no TMessageBox class)
- `messageBox()` and `messageBoxRect()` functions
- `inputBox()` and `inputBoxRect()` for input dialogs

### Key Features

1. **Message Box Functions**:
   ```cpp
   ushort messageBox(TStringView msg, ushort aOptions);
   ushort messageBoxRect(const TRect &r, TStringView msg, ushort aOptions);
   ```

2. **Complete Constants**:
   ```cpp
   // Message types
   mfWarning = 0x0000, mfError = 0x0001, mfInformation = 0x0002, mfConfirmation = 0x0003

   // Button flags
   mfYesButton = 0x0100, mfNoButton = 0x0200, mfOKButton = 0x0400, mfCancelButton = 0x0800
   mfYesNoCancel = mfYesButton | mfNoButton | mfCancelButton
   mfOKCancel = mfOKButton | mfCancelButton
   ```

3. **Dynamic Sizing**:
   - `makeRect()` function calculates optimal size
   - Text width analysis for multi-line support
   - Desktop-relative centering

4. **Button Management**:
   - Array-based button definitions
   - Command mapping to button types
   - Automatic layout calculation

5. **Text Localization**:
   - `MsgBoxText` class with static text constants
   - Separate button and title text definitions

## Architectural Differences

### API Design
- **C++**: Function-based API with global functions
- **Go**: Object-oriented with struct embedding TDialog

### Memory Management
- **C++**: Manual `new`/`destroy` pattern
- **Go**: Garbage collected, no explicit cleanup

### Execution Model
- **C++**: Synchronous `execView()` call
- **Go**: Asynchronous channel-based execution

### Text Handling
- **C++**: Supports varargs formatting via `vFmtStr()`
- **Go**: Simple string splitting on newlines

## Standard Patterns

### Dialog Construction
1. Calculate message dimensions
2. Create centered bounds rectangle
3. Create dialog with appropriate title
4. Add static text for message content
5. Add buttons based on options
6. Center button layout
7. Select first button

### Modal Execution
1. Create dialog instance
2. Execute dialog modally
3. Return result code
4. Clean up dialog

### Button Layouts
- Buttons sized to content with 2-character spacing
- Centered horizontally in dialog
- Positioned at bottom with 3-row margin

## Integration Patterns

### Application Framework
- **C++**: Direct `TProgram::application->execView()` call
- **Go**: Uses `ProgramInstance.ExecuteDialog()` with channels

### Screen Management
- **C++**: Uses `TProgram::deskTop->size` for centering
- **Go**: Uses `Screen.GetSize()` with fallback

## Recommendations

### Missing Constants
Add missing message flag constants to maintain API compatibility:
```go
const (
    MfWarning      uint16 = 0x0000
    MfError        uint16 = 0x0001
    MfInformation  uint16 = 0x0002
    MfConfirmation uint16 = 0x0003

    MfYesButton    uint16 = 0x0100
    MfNoButton     uint16 = 0x0200
    MfCancelButton uint16 = 0x0800

    MfYesNoCancel  uint16 = MfYesButton | MfNoButton | MfCancelButton
)
```

### Text Formatting
Consider adding format string support similar to C++ implementation.

### Sizing Algorithm
Implement more sophisticated text measurement similar to C++ `strwidth()` function.

## Consistency Status

**Mostly Consistent** - The Go implementation follows the same patterns as C++ but has some missing constants and simplified text handling. The core dialog construction and execution patterns are well preserved.