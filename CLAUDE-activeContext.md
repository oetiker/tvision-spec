# Active Context - TVision Go Port

## Current State (2025-10-07)

**Status**: ✅ tvgen tool implemented with AST-based type qualification and strict validation

### Recently Completed: tvgen - Package-Agnostic Boilerplate Generator (2025-10-07)

**Implementation Complete:**
1. **Standalone tool** - `cmd/tvgen/` can be used in any Go project
2. **AST-based type qualification** - Generic, no hardcoded type lists
3. **Template extraction** - Discovers boilerplate templates from tvision package via `go/packages`
4. **Type discovery** - Scans target package for types needing boilerplate
5. **Strict validation** - Enforces helper pattern for ALL non-core types (no leaf exemption)
6. **Import management** - Automatically adds `import "github.com/oetiker/tvision-go/tvision"` for external packages

**Architecture:**
- `cmd/tvgen/main.go` - CLI interface and workflow coordination
- `cmd/tvgen/template.go` - Extract templates from tvision package
- `cmd/tvgen/scanner.go` - Discover types in target package
- `cmd/tvgen/generator.go` - Generate boilerplate with imports
- `cmd/tvgen/ast_qualify.go` - AST-based type qualification (no fallback!)
- `cmd/tvgen/util.go` - Shared utilities and data structures

**How It Works:**
1. Load tvision package using `go/packages` (syntax-only, no type-checking needed)
2. Find types with `// boilerplate:MethodName` annotations
3. Extract template signatures and bodies from comments
4. Scan target package for types embedding tvision types
5. Build inheritance chains following first embedded field
6. Validate helper pattern (ALL types must override helpers, not public methods)
7. Generate `*_gen.go` files with qualified types for external packages

**Type Qualification:**
- Parse signatures and bodies into AST
- Identify type names (uppercase identifiers, excluding builtins)
- Qualify with `tvision.` prefix using word boundary matching
- No hardcoded type list - completely generic!

**Validation:**
- Removed leaf type exemption
- ALL non-core types must follow helper pattern
- Found 162 violations in existing tvision code
- Clear error messages showing violations and fix suggestions

**Known Limitation - External Package Support:**
- Helpers are unexported (drawHelper, handleEventHelper, etc.)
- External packages can't call tvision helpers
- Two options:
  1. Export helpers (breaking change)
  2. Allow external leaf types to override public methods directly
- Currently BLOCKED pending design decision

**Usage:**
```bash
# Install
go install github.com/oetiker/tvision-go/cmd/tvgen@latest

# In target package
tvgen .

# Or via go generate
//go:generate tvgen .
```

**Testing:**
- ✅ Successfully generates boilerplate for tvision package (39 types, 300+ methods)
- ✅ AST qualification works correctly (TRect → tvision.TRect, etc.)
- ✅ Strict validation catches all 162 helper pattern violations
- ⚠️ External package support blocked by unexported helpers

**Files Modified:**
- Created `cmd/tvgen/` directory with 6 source files
- Modified `cmd/tvgen/go.mod` with `golang.org/x/tools` dependency
- No changes to tvision package yet (violations remain)

**Next Steps (Blocked):**
1. Decide on external package support strategy
2. Either export helpers OR document leaf-type exception
3. Update TVISION_GO_GUIDE.md with tvgen usage and limitations
4. Consider migration plan for 162 existing violations

### Previously Completed: Shadow System (2025-10-07)

**Status**: ✅ Shadow system fully fixed! All shadow tests passing! Bottom-right corner now correct!

**Issues Fixed:**
1. Window Exposure Bug - Windows weren't being rendered after insertion
2. Shadow Bottom-Right Corner - Missing 2x1 corner area where shadows meet

**Window Exposure Fix:**
- Added SfExposed propagation in SetState(SfVisible) handler (tview_core.go:328-331)
- Exact match to C++ tview.cpp:789-790
- When view becomes visible and owner is exposed, child gets SfExposed flag

**Shadow Corner Fix:**
- Bottom shadow was ending at `origin.x + size.x` (excluding corner)
- Changed tvwrite.go:300 to `tw.esi = bounds.B.X + ShadowSize.X`
- Bottom shadow now correctly spans `[origin.x + shadowSize.x, origin.x + size.x + shadowSize.x)`
- Includes the bottom-right corner where right and bottom shadows meet

**Architecture Cleanup:**
- Removed unused `DrawShadow()` methods from TWindow and TMenuBox
- Shadows handled entirely by tvwrite.go (matching C++ architecture)
- C++ TWindow has no drawShadow method - all shadow rendering is in tvwrite.cpp

**Results:**
- ✅ All 7 shadow visual tests passing (18 total test steps)
- ✅ Windows render correctly with proper exposure
- ✅ Shadow geometry matches C++ exactly (including bottom-right corner)
- ✅ Code architecture matches C++ (shadows via tvwrite, not TWindow)

## Recent Completions

### Helper Pattern Enforcement (✅ COMPLETE - 2025-09-26)
- Added validation to boilerplate generator for helper pattern violations
- Fixed 6/12 non-leaf types (TCluster, TDialog, TInputLine, TListBox, TListViewer, TMenuView)
- Remaining types deferred for menu system fix
- **Reference**: Helper pattern validation in gen_boilerplate_auto.go

### Multi-Level Boilerplate System (✅ COMPLETE - 2025-09-26)
- Extended boilerplate generation to handle deep inheritance chains (3+ levels)
- Pattern-based template detection (zero hardcoded type names)
- Fixed TFileDialog hangs and type preservation issues
- **Reference**: See archive/CLAUDE-multi-level-boilerplate.md for full implementation plan

### Visual Testing Synchronization (✅ COMPLETE - 2025-09-25)
- Implemented pending visual update registry
- Replaced arbitrary sleeps with deterministic waiting
- Button animation conversion from blocking to non-blocking
- Event queue enhancement with diagnostics API
- **Reference**: CLAUDE-visual-testing-sync.md for architecture

### Event Routing Fix (✅ COMPLETE - 2025-09-26)
- Fixed TProgramCore keyboard event routing to desktop
- Removed duplicate handleEventHelper call in TWindow
- Buttons now receive Enter key events correctly
- **Reference**: CLAUDE-troubleshooting.md "Button Not Receiving Enter Key Events"

## Test Status

**Passing**: 29+ tests ✅
**Known Failures**: ~10 tests (ESC propagation, clipping, some rendering)

## Quick Reference

### Generate Boilerplate (tvision package)
```bash
cd tvision && go generate
```

### Generate Boilerplate (external package)
```bash
cd mypackage && tvgen .
```

### Build tvgen Tool
```bash
cd cmd/tvgen && go build
```

### Debug Tests
```bash
env TVISION_DEBUG=1 go test ./tvision -v -run TestName -timeout 10s
```

### Update Snapshots
```bash
go test ./tvision -run TestName -update-snapshots
```

## Architecture Quick Facts

- **Pattern**: Helper methods with `actual` parameter for polymorphism
- **Lists**: Circular singly-linked (only `next` pointers)
- **Events**: TApplication → TProgramCore → TDeskTop → TWindow → TGroupCore → focused control
- **Testing**: Snapshot-based visual regression with synchronization
- **Boilerplate**: Generated via `tvgen` tool (AST-based, package-agnostic)
- **External Packages**: BLOCKED - helpers are unexported, need design decision

## Memory Bank Files

- **CLAUDE-patterns.md** - Code patterns and conventions
- **CLAUDE-decisions.md** - Architecture decisions and rationale
- **CLAUDE-troubleshooting.md** - Common issues and solutions
- **CLAUDE-visual-testing-sync.md** - Visual testing synchronization architecture
- **archive/** - Completed implementation plans and historical docs
