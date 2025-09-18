# Implementation Plan: TVision Go Port Idiomatic Migration

**Branch**: `001-we-are-in` | **Date**: 2025-09-09 | **Spec**: [spec.md](./spec.md)
**Input**: Feature specification from `/specs/001-we-are-in/spec.md`

## Execution Flow (/plan command scope)
```
1. Load feature spec from Input path
   → If not found: ERROR "No feature spec at {path}"
2. Fill Technical Context (scan for NEEDS CLARIFICATION)
   → Detect Project Type from context (web=frontend+backend, mobile=app+api)
   → Set Structure Decision based on project type
3. Evaluate Constitution Check section below
   → If violations exist: Document in Complexity Tracking
   → If no justification possible: ERROR "Simplify approach first"
   → Update Progress Tracking: Initial Constitution Check
4. Execute Phase 0 → research.md
   → If NEEDS CLARIFICATION remain: ERROR "Resolve unknowns"
5. Execute Phase 1 → contracts, data-model.md, quickstart.md, agent-specific template file (e.g., `CLAUDE.md` for Claude Code, `.github/copilot-instructions.md` for GitHub Copilot, or `GEMINI.md` for Gemini CLI).
6. Re-evaluate Constitution Check section
   → If new violations: Refactor design, return to Phase 1
   → Update Progress Tracking: Post-Design Constitution Check
7. Plan Phase 2 → Describe task generation approach (DO NOT create tasks.md)
8. STOP - Ready for /tasks command
```

**IMPORTANT**: The /plan command STOPS at step 7. Phases 2-4 are executed by other commands:
- Phase 2: /tasks command creates tasks.md
- Phase 3-4: Implementation execution (manual or via tools)

## Summary
Migration of TVision Go port from non-idiomatic patterns (Self pointers, multiple event loops) to idiomatic Go patterns using value embedding and a single event loop with a generic event capture stack mechanism.

## Technical Context
**Language/Version**: Go 1.23+ (using modern features like generics, better type inference)  
**Primary Dependencies**: None (core library refactoring)  
**Storage**: N/A (UI library refactoring)  
**Testing**: Go testing package, visual tests  
**Target Platform**: Cross-platform terminal UI
**Project Type**: single (library refactoring)  
**Performance Goals**: Not specified (not a concern per spec)  
**Constraints**: Must eliminate Self pointers, single event loop only  
**Scale/Scope**: Full TVision library migration (~30-40 components)

## Constitution Check
*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

**Simplicity**:
- Projects: 1 (tvision library refactoring)
- Using framework directly? YES (Go standard library only)
- Single data model? YES (view hierarchy remains same)
- Avoiding patterns? YES (removing Self pattern complexity)

**Architecture**:
- EVERY feature as library? YES (TVision is a library)
- Libraries listed: tvision (terminal UI framework)
- CLI per library: N/A (library refactoring, not new CLI)
- Library docs: Will update existing documentation

**Testing (NON-NEGOTIABLE)**:
- RED-GREEN-Refactor cycle enforced? YES
- Git commits show tests before implementation? YES
- Order: Contract→Integration→E2E→Unit strictly followed? YES
- Real dependencies used? YES (actual terminal I/O)
- Integration tests for: new libraries, contract changes, shared schemas? YES
- FORBIDDEN: Implementation before test, skipping RED phase

**Observability**:
- Structured logging included? YES (debug logging for event routing)
- Frontend logs → backend? N/A (single library)
- Error context sufficient? YES (clear error messages for capture stack)

**Versioning**:
- Version number assigned? TBD (major version bump likely)
- BUILD increments on every change? YES
- Breaking changes handled? YES (reversible migration phases)

## Project Structure

### Documentation (this feature)
```
specs/[###-feature]/
├── plan.md              # This file (/plan command output)
├── research.md          # Phase 0 output (/plan command)
├── data-model.md        # Phase 1 output (/plan command)
├── quickstart.md        # Phase 1 output (/plan command)
├── contracts/           # Phase 1 output (/plan command)
└── tasks.md             # Phase 2 output (/tasks command - NOT created by /plan)
```

### Source Code (repository root)
```
# Option 1: Single project (DEFAULT)
src/
├── models/
├── services/
├── cli/
└── lib/

tests/
├── contract/
├── integration/
└── unit/

# Option 2: Web application (when "frontend" + "backend" detected)
backend/
├── src/
│   ├── models/
│   ├── services/
│   └── api/
└── tests/

frontend/
├── src/
│   ├── components/
│   ├── pages/
│   └── services/
└── tests/

# Option 3: Mobile + API (when "iOS/Android" detected)
api/
└── [same as backend above]

ios/ or android/
└── [platform-specific structure]
```

**Structure Decision**: Option 1 (Single project - library refactoring)

## Phase 0: Outline & Research
1. **Extract unknowns from Technical Context** above:
   - For each NEEDS CLARIFICATION → research task
   - For each dependency → best practices task
   - For each integration → patterns task

2. **Generate and dispatch research agents**:
   ```
   For each unknown in Technical Context:
     Task: "Research {unknown} for {feature context}"
   For each technology choice:
     Task: "Find best practices for {tech} in {domain}"
   ```

3. **Consolidate findings** in `research.md` using format:
   - Decision: [what was chosen]
   - Rationale: [why chosen]
   - Alternatives considered: [what else evaluated]

**Output**: research.md with all NEEDS CLARIFICATION resolved

## Phase 1: Design & Contracts
*Prerequisites: research.md complete*

1. **Extract entities from feature spec** → `data-model.md`:
   - Entity name, fields, relationships
   - Validation rules from requirements
   - State transitions if applicable

2. **Generate API contracts** from functional requirements:
   - For each user action → endpoint
   - Use standard REST/GraphQL patterns
   - Output OpenAPI/GraphQL schema to `/contracts/`

3. **Generate contract tests** from contracts:
   - One test file per endpoint
   - Assert request/response schemas
   - Tests must fail (no implementation yet)

4. **Extract test scenarios** from user stories:
   - Each story → integration test scenario
   - Quickstart test = story validation steps

5. **Update agent file incrementally** (O(1) operation):
   - Run `/scripts/update-agent-context.sh [claude|gemini|copilot]` for your AI assistant
   - If exists: Add only NEW tech from current plan
   - Preserve manual additions between markers
   - Update recent changes (keep last 3)
   - Keep under 150 lines for token efficiency
   - Output to repository root

**Output**: data-model.md, /contracts/*, failing tests, quickstart.md, agent-specific file

## Phase 2: Task Planning Approach
*This section describes what the /tasks command will do - DO NOT execute during /plan*

**Task Generation Strategy**:
- Load `/templates/tasks-template.md` as base
- Follow TVision's actual dependency hierarchy
- No backward compatibility required
- Clean slate migration approach

**Dependency Hierarchy (Bottom-Up)**:
```
TScreen (foundation)
    ↓
TViewCore (new base for views)
    ↓
TGroupCore (new base for containers) 
    ↓
TProgram (app controller)
    ├── TDeskTop (TGroupCore-based)
    │   └── TBackground (TViewCore-based)
    ├── TMenuBar → TMenuView (TViewCore-based)
    └── TStatusLine (TViewCore-based)
    ↓
Windows/Dialogs (TGroupCore-based)
    ↓
Components (TViewCore-based)
```

**Migration Phases**:
1. **Foundation Layer**:
   - TScreen (already clean, no Self)
   - Create TViewCore (no Self pointer)
   - Create TGroupCore (no Self pointer)
   - New event system with capture stack

2. **Application Core**:
   - Migrate TProgram to use new bases
   - Single event loop (no local loops)
   - Capture stack implementation
   
3. **Required Components** (TProgram dependencies):
   - TDeskTop → uses TGroupCore
   - TBackground → uses TViewCore
   - TStatusLine → uses TViewCore
   - TMenuBar/TMenuView → uses TViewCore

4. **Container Views**:
   - TWindow → uses TGroupCore
   - TDialog → uses TGroupCore
   
5. **Leaf Components** (can be done in parallel):
   - TButton, TStaticText, TFrame
   - TCheckBox, TRadioButton
   - TInputLine, TListBox
   - TScrollBar, TMemo

**Testing Approach**:
- Test each layer before moving up
- Visual tests only for migrated components
- Ignore unmigrated component tests

**Estimated Output**: 35-45 hierarchical tasks in tasks.md

**IMPORTANT**: This phase is executed by the /tasks command, NOT by /plan

## Phase 3+: Future Implementation
*These phases are beyond the scope of the /plan command*

**Phase 3**: Task execution (/tasks command creates tasks.md)  
**Phase 4**: Implementation (execute tasks.md following constitutional principles)  
**Phase 5**: Validation (run tests, execute quickstart.md, performance validation)

## Complexity Tracking
*Fill ONLY if Constitution Check has violations that must be justified*

| Violation | Why Needed | Simpler Alternative Rejected Because |
|-----------|------------|-------------------------------------|
| [e.g., 4th project] | [current need] | [why 3 projects insufficient] |
| [e.g., Repository pattern] | [specific problem] | [why direct DB access insufficient] |


## Progress Tracking
*This checklist is updated during execution flow*

**Phase Status**:
- [x] Phase 0: Research complete (/plan command)
- [x] Phase 1: Design complete (/plan command)
- [x] Phase 2: Task planning approach described (/plan command - approach only, NOT tasks)
- [x] Phase 3: Tasks generated (/tasks command - 55 tasks created)
- [x] Phase 4: Implementation in progress
  - [x] T001-T006: Foundation layer (TViewCore, TGroupCore) - COMPLETE
  - [ ] T007-T013: Event system & capture stack
  - [ ] T014-T019: TScreen migration
  - [ ] T020-T025: TProgram refactoring
  - [ ] T026-T055: Component migrations
- [ ] Phase 5: Validation passed

**Gate Status**:
- [x] Initial Constitution Check: PASS
- [x] Post-Design Constitution Check: PASS
- [x] All NEEDS CLARIFICATION resolved
- [x] Complexity deviations documented (none needed)

## Implementation Notes (2025-09-09)

### Completed: Foundation Layer (T001-T006)
- **TViewCore**: Idiomatic base struct without Self pointer, using value embedding
- **TGroupCore**: Container with slice-based children (replacing linked lists)
- **Constants**: Using original Turbo Vision Sf* naming (removed unnecessary aliases)
- **Lock/Unlock**: Properly implemented based on C++ source - prevents redraws during batch operations
- **Performance**: Sub-nanosecond creation times, zero allocations for basic operations
- **Files renamed**: `tview.go` → `tview.go.self`, `tgroup.go` → `tgroup.go.self` (preserving old code)

### Key Decisions Made:
1. No backward compatibility required (per user directive)
2. Use original Turbo Vision constant names (Sf*, Gf*, etc.)
3. Lock/Unlock uses counter mechanism from C++ (not thread safety)
4. Direct use of tcell dependency (closely linked for events)
5. Type-safe aliases for all flag types (StateFlags, OptionFlags, etc.) for better IDE support and clarity

---
*Based on Constitution v2.1.1 - See `/memory/constitution.md`*