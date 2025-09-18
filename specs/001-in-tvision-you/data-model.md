# Data Model - TVision Go Port Evaluation

**Generated**: 2025-09-14
**Purpose**: Define the structure for capturing and organizing evaluation findings

## Core Entities

### 1. Component

Represents a discrete unit of functionality from TurboVision that has been ported to Go.

**Attributes**:
- `id`: Unique identifier (e.g., "TView", "TMenuBar")
- `cpp_file`: Original C++ source file path
- `go_file`: Corresponding Go source file path
- `type`: Component type (class, module, utility, etc.)
- `status`: Porting status (complete, partial, missing, added)
- `complexity`: Implementation complexity (simple, moderate, complex)
- `dependencies`: List of component IDs this depends on

**Relationships**:
- Has many `PortingDecisions`
- Has many `Inconsistencies`
- Has many `PatternApplications`

### 2. PortingDecision

Documents a specific choice made when translating C++ to Go.

**Attributes**:
- `id`: Unique identifier
- `component_id`: Reference to Component
- `category`: Decision category (structural, behavioral, naming, etc.)
- `cpp_pattern`: Original C++ pattern/approach
- `go_pattern`: Chosen Go implementation
- `rationale`: Why this approach was chosen
- `is_standard`: Boolean - follows established pattern?

**Relationships**:
- Belongs to `Component`
- May reference `DesignPattern`

### 3. DesignPattern

Reusable translation pattern applied across components.

**Attributes**:
- `id`: Pattern identifier (e.g., "virtual-to-interface")
- `name`: Human-readable pattern name
- `cpp_concept`: C++ concept being replaced
- `go_concept`: Go concept replacing it
- `description`: Detailed explanation
- `example_code_cpp`: Sample C++ code
- `example_code_go`: Sample Go code
- `usage_count`: Number of applications

**Relationships**:
- Used by many `PatternApplications`

### 4. PatternApplication

Instance of a design pattern being applied to a specific component.

**Attributes**:
- `id`: Unique identifier
- `component_id`: Reference to Component
- `pattern_id`: Reference to DesignPattern
- `location`: File location where applied
- `is_consistent`: Boolean - correctly applied?
- `notes`: Implementation-specific details

**Relationships**:
- Belongs to `Component`
- References `DesignPattern`

### 5. Inconsistency

Deviation from stated design principles or patterns.

**Attributes**:
- `id`: Unique identifier
- `component_id`: Reference to Component
- `type`: Inconsistency type (pattern, naming, logic, structure)
- `description`: What is inconsistent
- `expected`: What should be there
- `actual`: What is actually there
- `effort_hours`: Estimated fix effort in hours
- `effort_category`: Trivial/Minor/Moderate/Major
- `priority`: Fix priority (high for unintended deviations)
- `is_intentional`: Boolean - deliberate deviation?

**Relationships**:
- Belongs to `Component`
- May reference `DesignPattern`

### 6. ModernizationArea

Areas where Go port intentionally diverges for modern features.

**Attributes**:
- `id`: Identifier (e.g., "unicode-support")
- `name`: Modernization name
- `old_approach`: How C++ did it
- `new_approach`: How Go does it
- `benefits`: Why this is better
- `affected_components`: List of component IDs

**Relationships**:
- Affects many `Components`

### 7. EvaluationReport

Top-level container for all evaluation findings.

**Attributes**:
- `id`: Report identifier
- `version`: Report version
- `created_date`: When generated
- `total_components`: Count of components evaluated
- `total_inconsistencies`: Count of issues found
- `total_patterns`: Count of patterns identified
- `completion_percentage`: How much of codebase evaluated

**Relationships**:
- Contains all entities above

## State Transitions

### Component Status Flow
```
unanalyzed → analyzing → analyzed → documented → reviewed
```

### Inconsistency Status Flow
```
identified → documented → prioritized → assigned → fixed → verified
```

## Validation Rules

### Component Validation
- Must have either cpp_file OR go_file (can have both)
- If status is "complete", must have both files
- Dependencies must reference valid component IDs

### PortingDecision Validation
- Must belong to a valid component
- Category must be from defined list
- If is_standard=true, must reference a DesignPattern

### Inconsistency Validation
- Must belong to a valid component
- Effort hours must be positive number
- Effort category must match hours range:
  - Trivial: < 1 hour
  - Minor: 1-4 hours
  - Moderate: 4-16 hours
  - Major: > 16 hours

### PatternApplication Validation
- Must reference valid component and pattern
- Location must be valid file path within component

## Query Patterns

### Common Queries

1. **All inconsistencies by effort**
   ```
   SELECT * FROM Inconsistency
   ORDER BY effort_hours DESC
   ```

2. **Components with most inconsistencies**
   ```
   SELECT component_id, COUNT(*) as issue_count
   FROM Inconsistency
   GROUP BY component_id
   ORDER BY issue_count DESC
   ```

3. **Pattern usage statistics**
   ```
   SELECT pattern_id, COUNT(*) as usage_count
   FROM PatternApplication
   GROUP BY pattern_id
   ```

4. **Incomplete components**
   ```
   SELECT * FROM Component
   WHERE status != 'complete'
   ```

## Data Collection Strategy

### Phase 1: Component Inventory
1. Scan all *.go files in tvision/
2. Match with corresponding *.cpp files in cpp-source/
3. Create Component records

### Phase 2: Pattern Identification
1. Analyze common translation approaches
2. Create DesignPattern records
3. Link patterns to components

### Phase 3: Inconsistency Detection
1. Compare implementations against patterns
2. Identify deviations
3. Classify and document

### Phase 4: Report Generation
1. Aggregate all findings
2. Calculate statistics
3. Generate markdown reports

## Storage Format

All data will be stored in structured markdown files with YAML frontmatter for machine-readable metadata:

```yaml
---
component:
  id: TView
  cpp_file: cpp-source/tvision/tview.cpp
  go_file: tvision/tview.go
  status: complete
---

# Component: TView

## Porting Decisions
...

## Inconsistencies
...
```

This allows both human readability and programmatic processing.

---

*Data Model Complete - Ready for contract definition*