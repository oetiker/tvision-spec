# TVision Go Port Component Inventory

This document provides a comprehensive mapping between Go files in the TVision port and their corresponding C++ source files. The inventory tracks component types, analysis status, and relationships between implementations.

## Component Classification

- **Core**: Fundamental system components (TView, TProgram, TApplication)
- **UI**: User interface controls (TButton, TCheckbox, TInputLine, etc.)
- **System**: Platform/system integration (events, drawing, keyboard)
- **Utility**: Helper classes and utilities (geometry, collections, colors)
- **Modern**: Go-specific enhancements not in original TVision

## Component Inventory

| Go File | C++ File | Component Type | Analysis Status | Notes |
|---------|----------|----------------|-----------------|-------|
| constants.go | N/A - Go only | Utility | Pending | Go constants aggregation |
| debug.go | N/A - Go only | Utility | Pending | Debug utilities for Go port |
| globals.go | N/A - Go only | Utility | Pending | Global state management |
| interfaces.go | N/A - Go only | Core | Pending | Go interfaces for polymorphism |
| tapplication.go | tapplica.cpp + app.h | Core | Pending | Main application class |
| tbutton.go | tbutton.cpp | UI | Pending | Push button control |
| tcapture.go | N/A - Go only | Modern | Pending | Go-specific state capture system |
| tcheckbox.go | tcheckbo.cpp | UI | Pending | Checkbox control |
| tcluster.go | tcluster.cpp | UI | Pending | Radio button/checkbox cluster |
| tcollection.go | tcollect.cpp | Utility | Pending | Collection/container class |
| tcolor_convert.go | mapcolor.cpp | System | Pending | Color mapping and conversion |
| tcolor_extended.go | N/A - Go only | System | Pending | Extended color support |
| tcommandset.go | tcmdset.cpp | Utility | Pending | Command set management |
| tdesktop.go | tdesktop.cpp | Core | Pending | Desktop/background view |
| tdialog.go | tdialog.cpp | UI | Pending | Dialog box base class |
| tdrag.go | N/A - Go only | System | Pending | Drag and drop operations |
| tdrawbuffer.go | drawbuf.h + surface.h | System | Pending | Drawing buffer management |
| tevent.go | tevent.cpp | System | Pending | Event system |
| teventqueue.go | N/A - Go only | System | Pending | Event queue management |
| tfiledialog.go | tfildlg.cpp | UI | Pending | File selection dialog |
| tfileinputline.go | N/A - Go only | UI | Pending | File input line control |
| tfilelist.go | tfillist.cpp | UI | Pending | File list control |
| tframe.go | tframe.cpp | UI | Pending | Window frame |
| tgroup_core.go | tgroup.cpp | Core | Pending | Group/container base class |
| thistory.go | thistory.cpp | Utility | Pending | History list management |
| tindicator.go | tindictr.cpp | UI | Pending | Progress indicator |
| tinputline.go | tinputli.cpp | UI | Pending | Input line control |
| tkeyboard.go | tkey.cpp | System | Pending | Keyboard input handling |
| tkeyboard_simple.go | N/A - Go only | System | Pending | Simplified keyboard handling |
| tlabel.go | tlabel.cpp | UI | Pending | Static text label |
| tlistbox.go | tlistbox.cpp | UI | Pending | List box control |
| tlistviewer.go | tlstview.cpp | UI | Pending | List viewer base class |
| tmemo.go | tmemo.cpp | UI | Pending | Memo/text editor |
| tmenubar.go | tmenubar.cpp | UI | Pending | Menu bar |
| tmenu_builder.go | N/A - Go only | UI | Pending | Menu construction helper |
| tmessagebox.go | msgbox.cpp | UI | Pending | Message box dialog |
| tmulticheckboxes.go | tmulchkb.cpp | UI | Pending | Multiple checkbox control |
| toutline.go | toutline.cpp | UI | Pending | Outline/tree view |
| tpoint.go | ttypes.h | Utility | Pending | Point geometry type |
| tprogram.go | tprogram.cpp | Core | Pending | Program base class |
| tradiobutton.go | tradiobu.cpp | UI | Pending | Radio button control |
| trect.go | ttypes.h | Utility | Pending | Rectangle geometry type |
| tscreen.go | tscreen.cpp | System | Pending | Screen management |
| tscreen_extended.go | N/A - Go only | System | Pending | Extended screen features |
| tscrollbar.go | tscrlbar.cpp | UI | Pending | Scroll bar control |
| tscroller.go | tscrolle.cpp | UI | Pending | Scrollable view |
| tsortedlistbox.go | tsortcol.cpp | UI | Pending | Sorted list box |
| tstatictext.go | tstatict.cpp | UI | Pending | Static text display |
| tstatusline.go | tstatusl.cpp | UI | Pending | Status line |
| ttheme.go | N/A - Go only | System | Pending | Theme/styling system |
| tutils.go | misc.cpp + util.h | Utility | Pending | General utilities |
| tview_core.go | tview.cpp + views.h | Core | Pending | Base view class |
| twindow.go | twindow.cpp | UI | Pending | Window container |
| types.go | ttypes.h | Utility | Pending | Type definitions |
| visual_testing.go | N/A - Go only | Modern | Pending | Visual testing framework |
| visual_testing_diff.go | N/A - Go only | Modern | Pending | Visual diff utilities |
| visual_testing_rgb.go | N/A - Go only | Modern | Pending | RGB color testing |
| visual_testing_rgb_layered.go | N/A - Go only | Modern | Pending | Layered RGB testing |
| visual_testing_snapshot.go | N/A - Go only | Modern | Pending | Snapshot testing |
| visual_testing_yaml.go | N/A - Go only | Modern | Pending | YAML test configuration |

## Summary Statistics

- **Total Go Components**: 56
- **Mapped to C++ Components**: 42 (75%)
- **Go-Only Components**: 14 (25%)
- **Component Types**:
  - Core: 6 components
  - UI: 25 components
  - System: 12 components
  - Utility: 7 components
  - Modern: 6 components

## Analysis Notes

### Go-Only Components
The following components are Go-specific enhancements not present in the original C++ TVision:

1. **tcapture.go** - State capture system for testing and debugging
2. **teventqueue.go** - Enhanced event queue management
3. **tcolor_extended.go** - Extended color support beyond original TVision
4. **tdrag.go** - Modern drag and drop implementation
5. **tkeyboard_simple.go** - Simplified keyboard handling
6. **tmenu_builder.go** - Builder pattern for menu construction
7. **tscreen_extended.go** - Enhanced screen management features
8. **ttheme.go** - Theme and styling system
9. **visual_testing_*.go** - Complete visual testing framework (6 files)

### Naming Pattern Analysis
The Go port follows these naming conventions when mapping from C++ TVision:

- **Direct mapping**: `tbutton.go` → `tbutton.cpp`
- **Header aggregation**: `types.go` → `ttypes.h`
- **Functionality consolidation**: `tcolor_convert.go` → `mapcolor.cpp`
- **Modern extensions**: Files ending with `_extended`, `_simple`, or `_builder`

### Next Steps
1. Begin component analysis starting with Core components
2. Document API differences and Go idiom adaptations
3. Identify components requiring the most significant changes
4. Track progress through individual component analysis files

## Component Dependencies

### Core Components (High Priority)
1. `tview_core.go` - Base class for all views
2. `tgroup_core.go` - Container management
3. `tprogram.go` - Application lifecycle
4. `tapplication.go` - Main application class

### System Components (Medium Priority)
1. `tevent.go` / `teventqueue.go` - Event handling
2. `tscreen.go` / `tscreen_extended.go` - Display management
3. `tdrawbuffer.go` - Drawing operations
4. `tkeyboard.go` / `tkeyboard_simple.go` - Input handling

### UI Components (Variable Priority)
Priority determined by frequency of use and complexity of implementation.