# TFileDialog C++ Port Implementation Plan

**Date**: 2025-09-30
**Status**: Ready for implementation

## Executive Summary

The Go TFileDialog implementation has **significant gaps and incorrect implementations** compared to the C++ original. This document provides a comprehensive comparison and implementation plan to bring the Go port to parity with C++.

## Critical Issues Found

1. **Wrong constant values** for file dialog options (shifted by powers of 2)
2. **Missing TFileInfoPane** control entirely
3. **Missing THistory** control for file input
4. **Incorrect dialog layout** and control positioning
5. **Missing/incomplete Valid() method logic**
6. **Missing critical event handling** (cmFileDoubleClicked, cmFileFocused broadcasts)
7. **TFileInputLine missing broadcast event handling**
8. **TFileList missing broadcast events** (cmFileFocused, cmFileDoubleClicked)
9. **Missing helper functions** (isWild, validFileName, pathValid, isDir, fexpand, fnsplit, fnmerge)
10. **Missing GetFileName logic** with path expansion and wildcard handling
11. **Missing dynamic sizing logic** based on screen size

---

## Detailed Issue Analysis

### 1. Constants Are Wrong ⚠️ **CRITICAL**

**C++ (stddlg.h lines 378-388):**
```cpp
fdOKButton      = 0x0001,
fdOpenButton    = 0x0002,
fdReplaceButton = 0x0004,
fdClearButton   = 0x0008,
fdHelpButton    = 0x0010,
fdNoLoadDir     = 0x0100
```

**Go (constants.go lines 265-272):**
```go
FdOkButton     uint16 = 0x0001
FdOpenButton   uint16 = 0x0002
FdSaveButton   uint16 = 0x0004  // ❌ Should be fdReplaceButton
FdReplaceButton uint16 = 0x0008 // ❌ Wrong value, should be 0x0004
FdClearButton  uint16 = 0x0010  // ❌ Wrong value, should be 0x0008
FdHelpButton   uint16 = 0x0020  // ❌ Wrong value, should be 0x0010
FdCancelButton uint16 = 0x0040  // ❌ Not in C++ - Cancel is always present
FdNoLoadDir    uint16 = 0x0080  // ❌ Wrong value, should be 0x0100
```

**Impact:** All dialog option flags are wrong, causing incorrect button combinations.

**Fix:**
```go
FdOkButton      uint16 = 0x0001
FdOpenButton    uint16 = 0x0002
FdReplaceButton uint16 = 0x0004
FdClearButton   uint16 = 0x0008
FdHelpButton    uint16 = 0x0010
FdNoLoadDir     uint16 = 0x0100
```

---

### 2. Missing TFileInfoPane Control ⚠️ **CRITICAL**

**C++ (tfildlg.cpp lines 136-137):**
```cpp
insert( new TFileInfoPane( TRect( 1, 16, 48, 18 ) ) );
first()->growMode = gfGrowAll & ~gfGrowLoX;
```

The TFileInfoPane displays:
- Current directory path and wildcard (line 1)
- Selected file name, size, and timestamp (line 2)
- Updates via `cmFileFocused` broadcast events

**C++ Implementation (stddlg.cpp lines 291-326):**
```cpp
class TFileInfoPane : public TView
{
public:
    TSearchRec *f;
    TFileInfoPane(TRect r);
    virtual void draw();
    virtual TPalette& getPalette() const;
};

TFileInfoPane::TFileInfoPane(TRect r) : TView(r)
{
    f = 0;
    eventMask |= evBroadcast;
}

void TFileInfoPane::draw()
{
    // Draws two lines:
    // Line 1: Directory path and wildcard
    // Line 2: File name, size, and timestamp
}

TPalette& TFileInfoPane::getPalette() const
{
    static TPalette palette( cpInfoPane, sizeof( cpInfoPane )-1 );
    return palette;
}
```

**Go:** Completely missing. Needs new file `tfileinfopane.go`.

---

### 3. Missing THistory Control ⚠️ **HIGH**

**C++ (tfildlg.cpp lines 75-76):**
```cpp
insert( new THistory( TRect( 31, 3, 34, 4 ), fileName, histId ) );
first()->growMode = gfGrowLoX | gfGrowHiX;
```

**Go:** Missing entirely. File dialogs should have a history dropdown for previously entered paths.

**Action:** Need to check if THistory is implemented in Go port. If not, defer or implement stub.

---

### 4. Constructor Layout is Incorrect

**C++ Dialog Controls (in insertion order):**
1. TFileInputLine (line 65-68) - file input with growMode = gfGrowHiX
2. TLabel for input (70-74) - "~N~ame" label, growMode = 0
3. THistory (75-76) - history dropdown, growMode = gfGrowLoX | gfGrowHiX
4. TScrollBar (77-78) - vertical scrollbar for file list
5. TFileList (79-80) - file list, growMode = gfGrowHiX | gfGrowHiY
6. TLabel for files (81-82) - "~F~iles" label, growMode = 0
7. Conditional buttons (86-134) - all on right side with growMode = gfGrowLoX | gfGrowHiX
8. TFileInfoPane (136-137) - info pane at bottom, growMode = gfGrowAll & ~gfGrowLoX

**Go Implementation Issues:**
- Missing THistory control
- Missing TFileInfoPane control
- Missing "~F~iles" label above file list
- Button positioning logic is different (bottom instead of right side)
- GrowMode values don't match C++ (buttons should be gfGrowLoX | gfGrowHiX)

---

### 5. Missing Dynamic Sizing Logic ⚠️ **HIGH**

**C++ (tfildlg.cpp lines 140-167):**
The constructor has sophisticated logic to resize the dialog based on screen size:
- If screen width > 90: grow by 15 units (new size 79)
- If screen width > 63: use full width minus 7 on each side
- If screen height > 34: grow by 5 units (new height 29)
- If screen height > 25: use full height minus 3 on each side

**Go:** Static size, no adaptive sizing based on terminal dimensions.

---

### 6. GetFileName Logic is Incomplete ⚠️ **CRITICAL**

**C++ (tfildlg.cpp lines 209-228):**
```cpp
void TFileDialog::getFileName( char *s ) noexcept
{
    char buf[2*MAXPATH];
    char drive[MAXDRIVE];
    char path[MAXDIR];
    char name[MAXFILE];
    char ext[MAXEXT];
    char TName[MAXFILE];
    char TExt[MAXEXT];

    trim( buf, fileName->data );           // Trim whitespace
    fexpand( buf, directory );             // Expand to absolute path
    fnsplit( buf, drive, path, name, ext );// Split components
    if( name[0] == EOS && ext[0] == EOS )  // If no filename given
        {
        fnsplit( wildCard, 0, 0, TName, TExt ); // Use wildcard
        fnmerge( buf, drive, path, TName, TExt );
        }
    strcpy( s, buf );
}
```

**Go (tfiledialog.go lines 274-288):**
```go
func (d *TFileDialog) GetFileName() string {
    text := d.fileName.GetText()
    if text == "" {
        return d.fileList.GetSelectedFile()
    }
    if !filepath.IsAbs(text) {
        text = filepath.Join(d.directory, text)
    }
    return text
}
```

**Missing:**
- Whitespace trimming
- Path expansion (fexpand)
- Wildcard substitution when no filename given
- Path component splitting/merging

---

### 7. Valid() Method is Incomplete ⚠️ **CRITICAL**

**C++ (tfildlg.cpp lines 293-351):**
The Valid() method has complex logic:
1. Check if command is 0 (return true)
2. Call parent TDialog::valid()
3. Skip validation for cmCancel and cmFileClear
4. Get file name via getFileName()
5. **If wildcard path:** Check directory validity, update directory and wildcard, refresh file list
6. **If directory:** Check validity, update directory, refresh file list
7. **If valid file:** Return true
8. **Otherwise:** Show error message and return false

**Go:** Much simpler, missing wildcard/directory detection and refresh logic.

---

### 8. HandleEvent is Incomplete

**C++ (tfildlg.cpp lines 230-254):**
```cpp
void TFileDialog::handleEvent(TEvent& event)
{
    TDialog::handleEvent(event);
    if( event.what == evCommand )
        {
        switch( event.message.command )
            {
            case cmFileOpen:
            case cmFileReplace:
            case cmFileClear:
                endModal(event.message.command);
                clearEvent(event);
                break;
            }
        }
    else if( event.what == evBroadcast && event.message.command == cmFileDoubleClicked )
        {
        event.what = evCommand;
        event.message.command = cmOK;
        putEvent( event );
        clearEvent( event );
        }
}
```

**Go:** Missing the cmFileDoubleClicked → cmOK conversion logic.

---

### 9. TFileInputLine Missing Broadcast Handling ⚠️ **CRITICAL**

**C++ (stddlg.cpp lines 75-92):**
```cpp
void TFileInputLine::handleEvent( TEvent& event )
{
    TInputLine::handleEvent(event);
    if( event.what == evBroadcast &&
        event.message.command == cmFileFocused &&
        !(state & sfSelected)
      )
        {
        strcpy( data, ((TSearchRec *)event.message.infoPtr)->name );
        if( (((TSearchRec *)event.message.infoPtr)->attr & FA_DIREC) != 0 )
            {
            strcat( data, "\\" );
            strcat( data, ((TFileDialog *)owner)->wildCard );
            }
        selectAll( False );
        drawView();
        }
}
```

**Critical Behavior:** When a file is focused in the list, the input line automatically updates to show:
- Just the filename for regular files
- `filename\wildcard` for directories

**Go:** Missing entirely. The input line doesn't respond to file list focus changes.

**Fix:**
- Add `eventMask |= evBroadcast` in constructor
- Override handleEventHelper to check for cmFileFocused broadcasts
- Update data field and redraw when focused file changes

---

### 10. TFileList Missing Broadcast Events ⚠️ **CRITICAL**

**C++ (tfillist.cpp lines 74-83):**
```cpp
void TFileList::focusItem( short item )
{
    TSortedListBox::focusItem( item );
    message( owner, evBroadcast, cmFileFocused, list()->at(item) );
}

void TFileList::selectItem( short item )
{
    message( owner, evBroadcast, cmFileDoubleClicked, list()->at(item) );
}
```

**Go:** Missing broadcast messages entirely. The file list doesn't notify:
- The input line when focus changes (cmFileFocused)
- The info pane when focus changes (cmFileFocused)
- The dialog when item is double-clicked (cmFileDoubleClicked)

**Fix:**
- Override focusItemHelper to send cmFileFocused broadcast after parent call
- Override selectItemHelper to send cmFileDoubleClicked broadcast

---

### 11. Missing Helper Functions

The C++ implementation relies on several utility functions that are missing in Go:

**File System Checks:**
- `isWild(const char*)` - Check if path contains wildcards (* or ?)
- `validFileName(const char*)` - Check if filename is valid
- `pathValid(const char*)` - Check if path is valid/accessible
- `isDir(const char*)` - Check if path is a directory

**Path Manipulation:**
- `fexpand(char*, const char*)` - Expand relative path to absolute (lines 354-434 in tfillist.cpp)
- `fnsplit()` - Split path into drive, dir, name, ext
- `fnmerge()` - Merge components into path
- `getCurDir()` - Get current directory
- `trim()` - Trim whitespace from filename (lines 194-207)

**Go:** None of these helpers are implemented.

**Action:** Create `file_utils.go` with all helper functions using Go's `filepath`, `os`, and `strings` packages.

---

### 12. TFileList ReadDirectory Logic Incomplete

**C++ (tfillist.cpp lines 159-240):**
The readDirectory implementation:
1. First pass: Read regular files matching wildcard (lines 173-187)
2. Second pass: Read directories (lines 193-206)
3. Add ".." parent directory entry if not at root (lines 208-228)
4. Send cmFileFocused broadcast for first item or empty message (lines 233-239)
5. Show "too many files" warning if memory exhausted (line 231)

**Go:** Much simpler, missing:
- Two-pass approach (files then directories)
- Low memory handling
- Proper TSearchRec structure with attributes and timestamps
- Broadcast events after loading

---

## Missing Types

### TSearchRec - Incomplete

Not defined in Go but needed for:
```cpp
struct TSearchRec {
    uchar attr;      // File attributes (FA_DIREC, FA_RDONLY, etc.)
    int32_t time;    // File timestamp
    int32_t size;    // File size
    char name[MAXFILE+MAXEXT-1];
};
```

**Go equivalent needed:**
```go
type TSearchRec struct {
    Attr uint8      // File attributes (FA_DIREC, etc.)
    Time time.Time  // File timestamp
    Size int64      // File size
    Name string     // Filename
}
```

---

## Implementation Plan (37 Steps)

### Phase 1: Fix Constants and Add Missing Types (CRITICAL)
1. ✅ Fix file dialog option constants in constants.go
2. ✅ Define TSearchRec struct with proper fields
3. ✅ Define file attribute constants (FA_DIREC, FA_RDONLY, etc.)
4. ✅ Check if THistory exists, implement stub if needed

### Phase 2: Implement Helper Functions
5. ✅ Implement path utility functions (isWild, validFileName, pathValid, isDir)
6. ✅ Implement path manipulation (fexpand, fnsplit, fnmerge equivalent)
7. ✅ Implement trim() for filename cleanup
8. ✅ Implement getCurDir() wrapper

### Phase 3: Fix TFileList
9. ✅ Change TFileList to store TSearchRec instead of strings
10. ✅ Implement two-pass directory reading (files, then directories)
11. ✅ Add ".." parent directory entry handling
12. ✅ Override focusItemHelper() with cmFileFocused broadcast
13. ✅ Override selectItemHelper() with cmFileDoubleClicked broadcast
14. ✅ Update GetText() to return TSearchRec.Name
15. ✅ Add proper error handling

### Phase 4: Fix TFileInputLine
16. ✅ Add eventMask |= evBroadcast in constructor
17. ✅ Override handleEventHelper to listen for cmFileFocused
18. ✅ Implement auto-update logic (file vs directory with wildcard)
19. ✅ Add selectAll and redraw calls

### Phase 5: Implement TFileInfoPane
20. ✅ Create new file `tfileinfopane.go`
21. ✅ Define TFileInfoPane struct embedding TView
22. ✅ Add field for current TSearchRec pointer
23. ✅ Implement constructor with eventMask |= evBroadcast
24. ✅ Override handleEventHelper to listen for cmFileFocused
25. ✅ Implement drawHelper to show path/wildcard and file info
26. ✅ Implement GetPalette() with cpInfoPane

### Phase 6: Fix TFileDialog Constructor
27. ✅ Add THistory control after input line (if THistory exists)
28. ✅ Add "~F~iles" label above file list
29. ✅ Add TFileInfoPane at bottom (rect 1,16,48,18)
30. ✅ Fix button positioning (right side, not bottom)
31. ✅ Fix all growMode values to match C++
32. ✅ Add dynamic sizing logic based on screen size
33. ✅ Store pointers to fileName, fileList, fileInfo for later use

### Phase 7: Fix TFileDialog Methods
34. ✅ Implement complete GetFileName() with trim, fexpand, wildcard substitution
35. ✅ Implement complete Valid() with wildcard/directory handling
36. ✅ Add checkDirectory() helper method
37. ✅ Fix HandleEvent() to convert cmFileDoubleClicked → cmOK

### Phase 8: Testing
38. ✅ Run `go test ./tvision -v -run TestTFileDialogVisual -timeout 30s`
39. ✅ Test wildcard pattern changes
40. ✅ Test directory navigation
41. ✅ Test file selection and double-click
42. ✅ Test all button options
43. ✅ Test file info pane updates
44. ✅ Test dialog resizing behavior

---

## File Locations

**C++ Source Files:**
- `/scratch/oetiker/tvision-spec/cpp-source/include/tvision/stddlg.h` - Class definitions
- `/scratch/oetiker/tvision-spec/cpp-source/source/tvision/tfildlg.cpp` - TFileDialog implementation
- `/scratch/oetiker/tvision-spec/cpp-source/source/tvision/stddlg.cpp` - TFileInputLine, TFileInfoPane
- `/scratch/oetiker/tvision-spec/cpp-source/source/tvision/tfillist.cpp` - TFileList, path utilities
- `/scratch/oetiker/tvision-spec/cpp-source/source/tvision/tvtext2.cpp` - Text constants (lines 142-150)
- `/scratch/oetiker/tvision-spec/cpp-source/include/tvision/util.h` - Utility function declarations

**Go Source Files:**
- `/scratch/oetiker/tvision-spec/tvision/tfiledialog.go` - TFileDialog implementation
- `/scratch/oetiker/tvision-spec/tvision/tfileinputline.go` - TFileInputLine implementation
- `/scratch/oetiker/tvision-spec/tvision/tfilelist.go` - TFileList implementation
- `/scratch/oetiker/tvision-spec/tvision/constants.go` - Constants (need fixing)
- `/scratch/oetiker/tvision-spec/tvision/file_utils.go` - Helper functions (to create)
- `/scratch/oetiker/tvision-spec/tvision/tfileinfopane.go` - TFileInfoPane (to create)

---

## Estimated Effort

**Total**: 2-3 days of focused development to bring to parity with C++ version

**Breakdown:**
- Phase 1-2: 4 hours (constants, types, helpers)
- Phase 3-4: 6 hours (TFileList, TFileInputLine)
- Phase 5: 4 hours (TFileInfoPane)
- Phase 6: 6 hours (TFileDialog constructor)
- Phase 7: 4 hours (TFileDialog methods)
- Phase 8: 4 hours (testing and debugging)

---

## Success Criteria

1. All file dialog constants match C++ values
2. TSearchRec properly tracks file attributes, size, and timestamp
3. All helper functions implemented and working
4. TFileList sends broadcast events on focus and selection
5. TFileInputLine responds to cmFileFocused broadcasts
6. TFileInfoPane displays current directory and file info
7. TFileDialog constructor matches C++ layout exactly
8. Directory navigation works (clicking directories, .., etc.)
9. Wildcard pattern changes refresh file list
10. Double-clicking files closes dialog
11. All visual tests pass
12. Dialog resizes properly based on screen size

---

## Notes

- THistory may not be implemented yet in Go port - check and defer if needed
- Dynamic sizing logic may need screen size API from TProgram
- Some C++ path functions (fexpand, fnsplit) may need platform-specific implementations
- Broadcast events are critical for the component interaction pattern
- Follow helper pattern for all overridden methods
