# Claude Context - TVision Go Port

## Project Overview

You are working on the Go port of TurboVision (a classic C++ TUI framework). 
The Go port lives in `/tvision/` and the original C++ source is in
`/cpp-source/`.

### Key Porting Principles
* C++ patterns → Go idioms (interfaces, embedding, channels)
* Helper pattern for polymorphism (see CLAUDE-patterns.md)
* Boilerplate generation via `go generate` (pattern-based, handles multi-level inheritance)
* Modernizations: Unicode, theme system, async I/O, visual testing

### Boilerplate System
* **Pattern-based detection**: Any type with `// boilerplate:MethodName` defines templates
* **Multi-level chains**: Automatic inheritance tracking via first embedded field
* **Type preservation**: Generated code passes actual type through entire chain
* **Zero hardcoding**: No type names in generator - fully convention-driven
* **Helper pattern validation**: Enforces that non-leaf types override helpers, not public methods
* **CRITICAL**: Boilerplate annotations ONLY on public methods in base types, NEVER on helper methods
* **Run**: `cd tvision && go generate` or `go run gen_boilerplate_auto.go`

#### Critical Embedding Rules
* **First embedded field defines inheritance chain**: Generator follows the chain of the FIRST embedded field only
* **Field order is critical**: The type that provides the view hierarchy methods MUST be the first embedded field
* **Example**: TApplication must embed TProgramCore first (not TSubsystemsInit) to inherit view methods
* **No manual interface methods**: Never manually implement Draw(), DrawView(), HandleEvent() etc - always use generated versions
* **Override helpers only**: Customize behavior by overriding helper methods (drawHelper, handleEventHelper) not public methods

## Core Principles

* **Stay close to C++ logic** - Use code-searcher agent to investigate original implementation algorithm
* **Visual testing** - Tests compare screen snapshots in `.snapshots` folders
* **Debug with**: `env TVISION_DEBUG=1 go test ./tvision -v -run TestName -timout 10s`

### Critical View Linking - Implementation Details

* **Circular singly-linked list** - Only `next` pointers, PrevView() is O(n)
* **Z-order**: first=bottom (behind), last=top (front)
* **Mouse events**: Iterate FORWARD (first to last) per C++ `firstThat`
* **GetNext() vs NextView()**: GetNext() returns raw circular pointer, NextView() returns nil at end for safe iteration
* **Embedding pitfall**: Types that embed other views (e.g., TMenuBar embeds *TMenuView) must override NextView/PrevView to pass correct receiver
* See **CLAUDE-patterns.md** for complete circular list and boilerplate patterns

### Critical Event Routing - Implementation Details

* **Event flow chain**: TApplication → TProgramCore → TDeskTop → TWindow → TGroupCore → focused control
* **TProgramCore MUST route EvKeyDown**: After handling Alt+numbers, route keyboard events to desktop (tprogram_core.go:1071-1080)
* **Each level handles then delegates**: Handle own shortcuts first, then pass to children
* **Focused view gets priority**: TGroupCore routes to `current` (focused child) in PhaseFocusing
* **Return semantics**: Return `true` if handled (stops propagation), `false` if not (allows parent to try)
* See **CLAUDE-patterns.md** for complete event routing architecture and **CLAUDE-decisions.md** for rationale

## AI Guidance

### Working Principle: Oversight Model

**Main session = Oversight and coordination. Task agents = Actual work.**

* **Task agents for substantive work** - Reading code, implementing features, debugging, testing, analysis
* **Main session maintains oversight** - Planning, coordination, reviewing results, updating memory bank
* **Preserve main context** - Keep main session context for high-level understanding, not implementation details
* **Delegate deeply** - Give task agents full context and authority to complete work autonomously
* **IMPORTANT: When you ARE a Task agent do not try to SUB-DELEGATE! One level is perfect

### When to Use Task Agents

**Use general-purpose agent for:**
- Implementing features (reading files, writing code, running tests)
- Debugging issues (investigating bugs, analyzing logs, testing fixes)
- Code analysis (understanding implementations, tracing logic)
- Testing and verification (running test suites, validating behavior)
- Any work requiring multiple file reads/edits

**Use code-searcher agent for:**
- Finding code patterns across codebase
- Locating specific implementations
- Understanding C++ source behavior
- Architecture analysis

**Main session should:**
- Receive user requests and plan approach
- Launch task agents with clear objectives
- Review task agent results
- Update memory bank with findings
- Coordinate multi-step work across agents
- Maintain high-level understanding

### Task Agent Best Practices

* **Give complete context** - Include background, files involved, success criteria, constraints
* **Set clear objectives** - Define what "done" looks like
* **Grant autonomy** - Let agents make implementation decisions within scope
* **Review results** - Check agent reports, ask clarifying questions if needed
* **Update memory bank** - Transfer key findings from agents to CLAUDE-*.md files

### General Guidance

* After receiving tool results, carefully reflect on their quality and determine optimal next steps before proceeding. Use your thinking to plan and iterate based on this new information, and then take the best next action.
* For maximum efficiency, whenever you need to perform multiple independent operations, invoke all relevant tools simultaneously rather than sequentially.
* Before you finish, please verify your solution
* Do what has been asked; nothing more, nothing less.
* NEVER create files unless they're absolutely necessary for achieving your goal.
* ALWAYS prefer editing an existing file to creating a new one.
* NEVER proactively create documentation files (*.md) or README files. Only create documentation files if explicitly requested by the User.
* When you update or modify core context files, also update markdown documentation and memory bank
* When asked to commit changes, exclude CLAUDE.md and CLAUDE-*.md referenced memory bank system files from any commits. Never delete these files.

## Memory Bank System

This project uses a structured memory bank system with specialized context files. Always check these files for relevant information before starting work:

### Core Context Files

* **CLAUDE-activeContext.md** - Current session state and recent completions
* **CLAUDE-patterns.md** - Established code patterns and conventions (helper pattern, boilerplate, circular lists, event routing)
* **CLAUDE-decisions.md** - Architecture decisions and rationale (TProgram refactoring, event routing, C++ fidelity, Go enhancements)
* **CLAUDE-troubleshooting.md** - Current known issues and common solutions
* **CLAUDE-visual-testing-sync.md** - Visual testing synchronization architecture
* **archive/** - Completed implementation plans and historical documentation

**Important:** Always reference the active context file first to understand current state and recent work.

## Tool Preferences

* Use internal Tools whenever possible
* Use perl one-liners over shell scripts and pipes
* Search files with `rg --text "pattern"` (do not use grep)
* Find files with `fdfind "name"` (do not use find)
* List files with `fdfind . -t f` (do not use find)
* NEVER try to using *.x and pipes
* NEVER edit files with sed!