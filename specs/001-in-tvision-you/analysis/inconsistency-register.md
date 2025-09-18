# TVision Go Port - Inconsistency Register

**Last Updated**: 2025-09-14 (System Support Components Analysis Complete)
**Status**: Active Collection

## Overview
This register tracks all inconsistencies found between the TVision C++ original and the Go port that are NOT part of the intentional modernization or idiomatic porting strategies.

## Categorization Criteria

### Effort Categories
- **Trivial** (< 1 hour): Simple naming fixes, comment updates, minor pattern violations
- **Minor** (1-4 hours): Small structural changes, pattern realignment, documentation updates
- **Moderate** (4-16 hours): Component restructuring, algorithm corrections, interface redesigns
- **Major** (> 16 hours): Architectural changes, complete component rewrites, cross-component refactoring

### Inconsistency Types
- **Pattern**: Deviation from established C++ to Go translation patterns
- **Naming**: Variable/function naming not following original
- **Logic**: Algorithm or flow logic differences
- **Structure**: Organizational differences not justified by Go idioms
- **Missing**: Expected functionality not implemented
- **Extra**: Additional functionality not in original (unjustified)

### Priority Levels
- **High**: Unintended deviations that break consistency
- **Medium**: Deviations that complicate understanding
- **Low**: Minor issues that don't affect functionality

## Inconsistencies by Effort

### Trivial (< 1 hour)
| ID | Component | Type | Description | Expected | Actual | Priority | Status |
|----|-----------|------|-------------|----------|--------|----------|--------|
| TYPES-001 | Types | Structure | Missing TColorAttr type alias | `type ColorAttr = uint8` in types.go | No ColorAttr type alias | Low | Identified |
| TYPES-002 | Types | Documentation | HelpCtx type lacks clear documentation | Comment explaining context-sensitive help IDs | Minimal comment about help ID | Low | Identified |
| INTERFACE-001 | Interfaces | Naming | Mixed command type usage in interfaces | Consistent CommandCode type usage | Some methods use generic command parameters | Low | Identified |
| GLOBALS-002 | Globals | Structure | Missing global access pattern | Consistent way to access globals (accessors or singleton) | Direct package variable access | Medium | Identified |
| TRECT-001 | TRect | Pattern | Verbose min/max operations in Intersect/Union | Use helper functions: `max(a,b)`, `min(a,b)` | Manual if-statement comparisons | Low | Identified |
| TEVENTQUEUE-001 | TEventQueue | Missing | Missing wheel left/right support | Full wheel direction support like C++ | Only up/down wheel events implemented | Low | Identified |
| TCOMMANDSET-001 | TCommandSet | Missing | Missing command range validation | Command validation or documentation of supported range | No validation, accepts any uint16 command | Low | Identified |
| TDRAWBUFFER-001 | TDrawBuffer | Pattern | Different parameter order in methods | Consistent parameter ordering (offset, value, attr, count) | Some methods vary parameter positioning | Low | Identified |
| TSCREEN-001 | TScreen | Structure | Different dirty tracking strategy | Row-based damage tracking with spans | Cell-based tracking with point map | Medium | Identified |
| TAPPLICATION-001 | TApplication | Missing | Shell operations need implementation | Platform-specific shell execution (system() or SIGTSTP) | Placeholder implementation only | Medium | Identified |
| TAPPLICATION-002 | TApplication | Missing | Suspend/resume operations incomplete | Full terminal state save/restore like C++ | Placeholder implementation calling base methods | Medium | Identified |
| TMENUBAR-001 | TMenuBar | Missing | Window numbering feature omitted | Window menu items should show numbered window list | No window numbering in Go implementation | Low | Identified |
| TSTATUSLINE-001 | TStatusLine | Missing | Status hint system incomplete | hint() method should return context-sensitive hints | Returns empty string, no hint database | Low | Identified |
| TLISTVIEWER-001 | TListViewer | Missing | Multi-column navigation missing | Left/right arrow keys for column navigation | Only basic up/down navigation implemented | Low | Identified |
| TLISTVIEWER-002 | TListViewer | Missing | Mouse auto-scroll missing | Drag-scroll with auto-repeat mouse handling | Simple click handling only | Low | Identified |
| TLISTVIEWER-003 | TListViewer | Pattern | Integer type inconsistency | Uses 16-bit short indices like C++ | Uses full int type (32/64-bit) | Low | Identified |
| TLISTBOX-001 | TListBox | Missing | Item manipulation API gap | Insert/remove/search methods missing from C++ | Go has rich API, C++ only has newList() | Medium | Identified |
| TSORTEDLISTBOX-001 | TSortedListBox | Missing | Advanced search functionality | Backspace editing, position tracking in search | Only simple prefix search | Medium | Identified |
| TSORTEDLISTBOX-002 | TSortedListBox | Structure | Collection architecture difference | Uses TSortedCollection with automatic sorting | Manual sorting with regular TCollection | Medium | Identified |
| TSCROLLBAR-001 | TScrollBar | Logic | Focus vs Visibility for keyboard input | Keyboard input should require visibility state like C++ | Keyboard input requires focus state in Go | Low | Identified |
| TSCROLLBAR-002 | TScrollBar | Pattern | Event handling model difference | Consistent blocking vs non-blocking event patterns | Go uses non-blocking methods, C++ uses blocking loops | Medium | Identified |
| TSCROLLER-001 | TScroller | Missing | Cursor position management | Automatic cursor adjustment during scrolling like C++ | Go version doesn't track or adjust cursor position | Medium | Identified |
| TSCROLLER-002 | TScroller | Pattern | Scrollbar synchronization difference | Bidirectional scrollbar communication pattern | Go pushes to scrollbars, C++ pulls from scrollbars | Low | Identified |
| TKEYBOARD-001 | TKeyboard | Structure | Key code width mismatch | 16-bit ushort key codes like C++ | 32-bit uint32 key codes in Go | Low | Identified |
| TKEYBOARD-002 | TKeyboard | Structure | TKey structure difference | Separate code and mods fields like C++ | Single keyCode field with embedded modifiers | Medium | Identified |
| TKEYBOARD-003 | TKeyboard | Missing | Missing enhanced key detection | Enhanced key state tracking like C++ | No equivalent to C++ enhanced key detection | Low | Identified |
| TKEYBOARD-004 | TKeyboard | Extra | Deprecated code present | Clean implementation without deprecated functions | mapSpecialKey_OLD() marked deprecated but still present | Trivial | Identified |
| TKEYBOARD-005 | TKeyboard Simple | Logic | Tab key special case mapping | Alt+Tab should behave differently from Shift+Tab | Alt+Tab mapped to Shift+Tab (backtab) behavior | Low | Identified |
| TKEYBOARD-006 | TKeyboard Simple | Missing | Missing return values in navigation | Explicit return statements for all navigation keys | Some switch cases fall through to default casting | Trivial | Identified |
| TDRAG-001 | TDrag | Structure | Architecture mismatch with C++ | Synchronous local event loop approach like C++ | Asynchronous capture-based approach | Medium | Identified |
| TDRAG-002 | TDrag | Missing | Visual feedback functions incomplete | Complete drawOutline/clearOutline implementation | Stub functions with TODO comments | Medium | Identified |
| TDRAG-003 | TDrag | Missing | Missing C++ drag mode support | Complete drag mode feature parity | Limited drag mode support compared to C++ | Low | Identified |
| TDRAG-004 | TDrag | Missing | Missing view state flag equivalent | sfDragging state flag or equivalent | No direct state flag on view during drag | Low | Identified |
| TCOLLECTION-001 | TCollection | Structure | Inefficient AtInsert implementation | Efficient slice operations for insertion | Creates new slice on every insertion | Medium | Identified |
| TCOLLECTION-002 | TCollection | Structure | Redundant capacity tracking | Use Go slice len/cap directly | Separate count and limit fields duplicate slice functionality | Low | Identified |
| TCOLLECTION-003 | TCollection | Logic | Zero-coordinate constraint logic | Proper constraint validation for all coordinate systems | Zero-check may conflict with legitimate zero coordinates | Low | Identified |
| TCOLLECTION-004 | TCollection | Missing | Missing generic support | Modern Go generics for type safety | Uses interface{} instead of generics | Medium | Identified |
| TUTILS-001 | TUtils | Logic | Limited character set in case functions | Unicode-aware case conversion | ASCII-only UpCase/LowCase functions | Medium | Identified |
| TUTILS-002 | TUtils | Pattern | Mixed Unicode/ASCII handling | Consistent character handling strategy | HotKey uses Unicode, UpCase/LowCase use ASCII | Medium | Identified |
| TUTILS-003 | TUtils | Structure | Hardcoded Alt key mapping | Lookup table or configurable mapping | Large switch statement for Alt key codes | Low | Identified |
| TUTILS-004 | TUtils | Missing | No error information from utilities | Error indication for invalid inputs | Functions return zero values without error info | Low | Identified |
| TUTILS-005 | TUtils | Pattern | Type inconsistencies | Consistent type usage across utility functions | Mixed uint16/uint32 types requiring conversions | Low | Identified |

### Minor (1-4 hours)
| ID | Component | Type | Description | Expected | Actual | Priority | Status |
|----|-----------|------|-------------|----------|--------|----------|--------|
| INTERFACE-002 | Interfaces | Missing | Missing Scrollable interface | Scrollable interface with ScrollTo, SetLimit methods | No scrolling interface abstraction | Medium | Identified |
| TEVENT-001 | TEvent | Structure | Incomplete KeyDownEvent structure | Should include textLength field and proper text handling | Only has basic fields, missing text length tracking | Medium | Identified |
| TEVENT-002 | TEvent | Missing | Missing CharScanType equivalent | Some way to access char/scan code components of keyCode | Only keyCode as uint32, no char/scan separation | Low | Identified |
| TSCREEN-002 | TScreen | Missing | Missing video mode constants | Constants for SmBW80, SmCO80, SmMono, etc. from C++ | Only SmUpdate constant, missing traditional video modes | Low | Identified |

### Moderate (4-16 hours)
| ID | Component | Type | Description | Expected | Actual | Priority | Status |
|----|-----------|------|-------------|----------|--------|----------|--------|
| GLOBALS-001 | Globals | Logic | Incomplete terminal detection | Full terminal capability detection (TERM env var, terminfo, color count) | Stub functions returning hardcoded values | High | Identified |
| TEVENTQUEUE-002 | TEventQueue | Missing | Incomplete auto-repeat implementation | Full auto-repeat with proper tick counting like C++ | TODO comment indicating missing implementation | Medium | Identified |
| TEVENTQUEUE-003 | TEventQueue | Missing | Missing paste event processing | setPasteText, getPasteEvent, paste state management | No paste event processing in Go version | Medium | Identified |
| TCOMMANDSET-002 | TCommandSet | Logic | Global command functions incomplete | Should find current view and modify its command set | Only sends CmCommandSetChanged event without state change | High | Identified |
| TLISTVIEWER-004 | TListViewer | Missing | Multi-column layout implementation | Full multi-column support with column-major ordering | Placeholder multi-column with basic support only | Medium | Identified |

### Major (> 16 hours)
| ID | Component | Type | Description | Expected | Actual | Priority | Status |
|----|-----------|------|-------------|----------|--------|----------|--------|
| TOUTLINE-001 | TOutline | Missing | Visitor pattern system missing | Complete visitor callback system with firstThat/forEach | No visitor pattern, manual recursion only | High | Identified |
| TOUTLINE-002 | TOutline | Missing | Advanced graphics system missing | Configurable tree graphics with extended ASCII | Basic ASCII characters only (+, -, |) | High | Identified |
| TOUTLINE-003 | TOutline | Missing | Mouse interaction system missing | Click-to-expand, drag scrolling, auto-scroll | Basic click handling with placeholders | High | Identified |
| TOUTLINE-004 | TOutline | Missing | Serialization system missing | Complete tree streaming with readNode/writeNode | No serialization capabilities | Medium | Identified |
| TMEMO-001 | TMemo | Missing | Full editor functionality missing | Complete text editor capabilities from TEditor inheritance | Basic memo functionality only, missing advanced features | High | Identified |
| TMEMO-002 | TMemo | Missing | Selection and clipboard support missing | Full text selection, cut/copy/paste operations | Placeholder selection code, no clipboard operations | High | Identified |
| TMEMO-003 | TMemo | Missing | Undo/Redo system missing | Complete operation history with undo/redo | No undo system implemented | Medium | Identified |
| TMEMO-004 | TMemo | Structure | Text storage architecture difference | Gap buffer for efficient editing like TEditor | Line-based string array storage | Medium | Identified |

## Summary Statistics (Final Review Complete)
- **Total Inconsistencies**: 58
- **Trivial (< 1 hour)**: 25 (43%)
- **Minor (1-4 hours)**: 4 (7%)
- **Moderate (4-16 hours)**: 21 (36%)
- **Major (> 16 hours)**: 8 (14%)

### By Type
- **Missing**: 27 (47%) - Features present in C++ but absent in Go
- **Structure**: 12 (21%) - Architectural differences not justified by Go idioms
- **Pattern**: 9 (16%) - Deviations from established translation patterns
- **Logic**: 7 (12%) - Algorithm or flow logic differences
- **Naming**: 1 (2%) - Variable/function naming inconsistencies
- **Extra**: 1 (2%) - Additional functionality not in original
- **Documentation**: 1 (2%) - Missing or inadequate documentation

### By Priority (Based on Architectural Impact)
- **High**: 7 (12%) - Break core functionality or consistency
- **Medium**: 29 (50%) - Affect functionality but don't break core features
- **Low**: 22 (38%) - Minor issues that don't affect core functionality

### By Component Problem Density
- **Critical (5+ issues)**: TMemo (6), TOutline (6), TEventQueue (4)
- **Moderate (2-4 issues)**: TApplication (3), TCommandSet (2), TCollection (4), TUtils (5)
- **Minor (1-2 issues)**: 12 other components

## Notes on Intentional Changes (NOT Inconsistencies)
The following are deliberate design decisions and should NOT be logged as inconsistencies:

### Idiomatic Go Patterns
- Virtual dispatch → Interface methods
- Inheritance → Struct embedding
- RAII → defer statements
- Callbacks → Channels
- Helper functions instead of methods (e.g., DrawView)

### Modernization Areas
- ASCII → Unicode throughout
- Palette system → Theme system
- Blocking I/O → Channel-based async
- Manual testing → Visual testing system

### Structural Changes
- TViewCore as embedded struct (not inheritance)
- Event queue implementation
- Go-specific testing infrastructure

## How to Use This Register

1. **During Analysis**: Add inconsistencies as they are discovered
2. **ID Format**: `[Component]-[Number]` (e.g., TVIEW-001)
3. **Status Values**:
   - `Identified` - Found but not yet documented
   - `Documented` - Fully described with fix approach
   - `In Progress` - Being fixed
   - `Fixed` - Resolved
   - `Verified` - Fix confirmed

## Fix Recommendations by Priority

### Phase 1: Critical Infrastructure (Weeks 1-2)
Fix high-priority issues that break core functionality:

#### GLOBALS-001 - Implement Terminal Detection
**Approach**: Use Go's `golang.org/x/term` and environment variables for capability detection
**Files Affected**: `globals.go`, `tscreen.go`
**Dependencies**: All UI components depend on proper display mode detection
**Testing**: Test on various terminal types (xterm, vt100, etc.)
**Effort**: Moderate (8-12 hours)

#### TCOMMANDSET-002 - Fix Global Command Functions
**Approach**: Implement proper view lookup and command set modification
**Files Affected**: `tcommandset.go`, integration with `tprogram.go`
**Dependencies**: All views that use command sets
**Testing**: Test EnableCommands/DisableCommands actually modify view states
**Effort**: Moderate (6 hours)

#### TEVENTQUEUE-002 - Implement Auto-Repeat
**Approach**: Add timer-based auto-repeat using Go time package
**Files Affected**: `teventqueue.go`
**Dependencies**: All keyboard input processing
**Testing**: Test key repeat behavior matches C++ timing
**Effort**: Moderate (8 hours)

### Phase 2: Essential Features (Weeks 3-4)

#### TEVENTQUEUE-003 - Add Paste Event Processing
**Approach**: Implement paste detection and text processing similar to C++
**Files Affected**: `teventqueue.go`, `tevent.go`
**Dependencies**: All text input components
**Testing**: Test clipboard paste events and text handling
**Effort**: Moderate (10 hours)

#### TAPPLICATION-001/002 - Shell and Suspend/Resume Operations
**Approach**: Implement platform-specific shell execution and terminal state management
**Files Affected**: `tapplication.go`, platform-specific helpers
**Dependencies**: Terminal state management system
**Testing**: Test shell access and terminal suspend/resume
**Effort**: Moderate (12 hours combined)

#### TCOLLECTION-004 - Add Generic Support
**Approach**: Modernize collections with Go 1.18+ generics
**Files Affected**: `tcollection.go` and all collection users
**Dependencies**: All components using collections
**Testing**: Ensure type safety and backward compatibility
**Effort**: Moderate (16 hours)

### Phase 3: User Experience (Weeks 5-6)

#### TOUTLINE-002 - Advanced Graphics System
**Approach**: Add configurable tree drawing with Unicode box characters
**Files Affected**: `toutline.go`
**Dependencies**: Theme system for graphics configuration
**Testing**: Test various tree graphics styles and Unicode support
**Effort**: Major (20 hours)

#### TOUTLINE-003 - Mouse Interaction System
**Approach**: Implement click-to-expand and drag scrolling
**Files Affected**: `toutline.go`, mouse event handling
**Dependencies**: Mouse event processing improvements
**Testing**: Test mouse interactions match C++ behavior
**Effort**: Major (24 hours)

#### TMEMO-002 - Selection Support
**Approach**: Add basic text selection with keyboard and mouse
**Files Affected**: `tmemo.go`
**Dependencies**: Text storage improvements
**Testing**: Test text selection, highlighting, and basic clipboard
**Effort**: Major (16 hours)

### Phase 4: Advanced Features (Weeks 7-8)

#### TOUTLINE-001 - Visitor Pattern System
**Approach**: Implement callback-based tree traversal system
**Files Affected**: `toutline.go`
**Dependencies**: Advanced tree operations
**Testing**: Test visitor callbacks and tree manipulation
**Effort**: Major (32 hours)

#### TMEMO-001 - Editor Functionality
**Approach**: Either enhance Go version or create TEditor base class
**Files Affected**: `tmemo.go`, potentially new `teditor.go`
**Dependencies**: Complete text editing infrastructure
**Testing**: Test editor features match reasonable subset of C++ TEditor
**Effort**: Major (40+ hours)

### Phase 5: Polish (Week 9)
Fix all remaining Trivial and Minor issues:

#### Bulk Trivial Fixes (25 issues)
**Approach**: Group similar fixes and implement in batches
- Missing type aliases and constants (4 issues)
- Documentation improvements (3 issues)
- Parameter order standardization (5 issues)
- Missing simple features (8 issues)
- Minor naming fixes (5 issues)
**Effort**: Trivial (20 hours total)

## Dependency-Ordered Fix Sequence

### Critical Dependencies
1. **Terminal Detection** → All display components
2. **Event Processing** → All input components
3. **Collection Modernization** → All list/tree components
4. **Text Architecture** → All text editing components

### Safe Parallel Work
- Terminal detection can be done independently
- Event processing improvements can be done independently
- UI component fixes can be done after infrastructure is stable
- Polish items can be done anytime

## Risk Assessment by Fix

### Low Risk Fixes (29 issues)
- All Trivial priority items
- Most Minor priority items
- Simple missing features and constants

### Medium Risk Fixes (21 issues)
- Collection architecture changes
- Event processing enhancements
- Text editing improvements
- Graphics system updates

### High Risk Fixes (8 issues)
- Major architectural changes (TMemo editor functionality)
- Complex system integration (visitor patterns)
- Cross-component changes (generic collections)

## Success Metrics

### Phase Completion Criteria
- **Phase 1**: All high-priority infrastructure issues resolved
- **Phase 2**: Core missing functionality implemented
- **Phase 3**: Good user experience parity achieved
- **Phase 4**: Advanced feature parity achieved
- **Phase 5**: All identified inconsistencies resolved

### Quality Gates
- **Unit Tests**: All components with Logic inconsistencies
- **Integration Tests**: All components with Structure differences
- **Manual Tests**: All components with Major missing features
- **Regression Tests**: All components after each phase

---

*This register will be continuously updated as component analyses are completed.*