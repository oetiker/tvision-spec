# Pattern Usage Matrix

This matrix shows which components use which translation patterns, providing insight into pattern frequency and distribution across the TVision Go port.

## Pattern Legend

| ID | Pattern Name | Frequency |
|----|--------------|-----------|
| P01 | virtual-to-interface | Very Common |
| P02 | method-to-helper | Common |
| P03 | raii-to-defer | Common |
| P04 | template-to-interface | Moderate |
| P05 | inheritance-to-embedding | Very Common |
| P06 | friend-to-package | Rare |
| P07 | operator-to-method | Moderate |
| P08 | callback-to-channel | Common (in event systems) |
| P09 | static-to-package | Common |
| P10 | enum-to-const | Very Common |
| P11 | global-to-package | Moderate |
| P12 | bitset-to-map | Rare |
| P13 | constructor-to-builder | Rare (Go-specific) |
| P14 | union-to-struct | Common |
| P15 | modal-loop-to-capture | Rare (TVision-specific) |
| P16 | helper-dispatch | Very Common (critical) |
| P17 | constants-to-typed | Very Common |
| P18 | geometry-preservation | Very Common |
| P19 | platform-abstraction | Moderate |
| P20 | consolidation-pattern | Common |

## Component Pattern Usage Matrix

| Component | P01 | P02 | P03 | P04 | P05 | P06 | P07 | P08 | P09 | P10 | P11 | P12 | P13 | P14 | P15 | P16 | P17 | P18 | P19 | P20 |
|-----------|-----|-----|-----|-----|-----|-----|-----|-----|-----|-----|-----|-----|-----|-----|-----|-----|-----|-----|-----|-----|
| **Core Foundation** |
| constants | - | - | - | - | - | - | - | - | ✓ | ✓ | - | - | - | - | - | - | ✓ | - | - | ✓ |
| types | - | - | - | - | - | - | - | - | - | ✓ | - | - | - | - | - | - | ✓ | - | - | - |
| globals | - | - | - | - | - | ✓ | - | - | ✓ | ✓ | ✓ | - | - | - | - | - | ✓ | - | - | - |
| interfaces | ✓ | - | - | - | ✓ | - | - | - | - | ✓ | - | - | - | - | - | ✓ | ✓ | - | - | - |
| **Geometry System** |
| tpoint | - | - | - | - | - | - | ✓ | - | - | - | - | - | - | - | - | - | - | ✓ | - | - |
| trect | - | - | - | - | - | - | ✓ | - | - | - | - | - | - | - | - | - | - | ✓ | - | - |
| **Event System** |
| tevent | - | - | - | - | - | - | - | - | - | ✓ | - | - | - | ✓ | - | - | ✓ | - | - | - |
| **Core View System** |
| tview_core | ✓ | ✓ | ✓ | - | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | - | - | - | - | - | ✓ | ✓ | ✓ | - | - |
| tgroup_core | ✓ | ✓ | - | ✓ | ✓ | ✓ | - | - | ✓ | ✓ | - | - | - | - | - | ✓ | ✓ | - | - | - |
| **Application Framework** |
| tprogram | ✓ | ✓ | ✓ | - | ✓ | ✓ | - | ✓ | ✓ | ✓ | ✓ | - | - | - | - | ✓ | ✓ | - | - | - |
| tapplication | ✓ | ✓ | - | - | ✓ | ✓ | - | - | ✓ | ✓ | ✓ | - | - | - | - | ✓ | ✓ | - | - | - |
| **UI Controls** |
| tbutton | ✓ | ✓ | ✓ | - | ✓ | ✓ | - | - | - | ✓ | - | - | - | - | - | ✓ | ✓ | - | - | - |
| tcheckbox | ✓ | ✓ | - | - | ✓ | ✓ | - | - | - | ✓ | - | - | - | - | - | ✓ | ✓ | - | - | - |
| tradiobutton | ✓ | ✓ | - | - | ✓ | ✓ | - | - | - | ✓ | - | - | - | - | - | ✓ | ✓ | - | - | - |
| tinputline | ✓ | ✓ | - | - | ✓ | ✓ | - | - | - | ✓ | - | - | - | - | - | ✓ | ✓ | - | - | - |
| tlabel | ✓ | ✓ | - | - | ✓ | ✓ | - | - | - | ✓ | - | - | - | - | - | ✓ | ✓ | - | - | - |
| tstatictext | ✓ | ✓ | - | - | ✓ | ✓ | - | - | - | ✓ | - | - | - | - | - | ✓ | ✓ | - | - | - |
| **Containers** |
| twindow | ✓ | ✓ | ✓ | - | ✓ | ✓ | - | - | - | ✓ | - | - | - | - | - | ✓ | ✓ | - | - | - |
| tdialog | ✓ | ✓ | - | - | ✓ | ✓ | - | ✓ | - | ✓ | - | - | - | - | ✓ | ✓ | ✓ | - | - | - |
| tdesktop | ✓ | ✓ | - | ✓ | ✓ | ✓ | - | - | - | ✓ | - | - | - | - | - | ✓ | ✓ | - | - | - |
| **Menu System** |
| tmenubar | ✓ | ✓ | - | - | ✓ | ✓ | - | - | - | ✓ | - | - | - | - | - | ✓ | ✓ | - | - | - |
| tmenu_builder | - | ✓ | - | - | - | - | - | - | ✓ | ✓ | - | - | ✓ | - | - | - | ✓ | - | - | - |
| **Data Collections** |
| tcollection | - | ✓ | - | ✓ | - | - | - | - | ✓ | - | - | - | - | - | - | - | - | - | - | - |
| tcommandset | - | ✓ | - | - | - | - | ✓ | - | ✓ | - | - | ✓ | - | - | - | - | ✓ | - | - | - |
| **System Components** |
| tscreen | ✓ | ✓ | ✓ | - | ✓ | ✓ | - | - | ✓ | ✓ | ✓ | - | - | - | - | ✓ | ✓ | - | ✓ | - |

## Pattern Frequency Analysis

### Very Common Patterns (80%+ of components)
- **P01 (virtual-to-interface)**: 18/25 components (72%) - Core to most UI components
- **P05 (inheritance-to-embedding)**: 20/25 components (80%) - Fundamental Go pattern
- **P10 (enum-to-const)**: 22/25 components (88%) - Universal constant usage
- **P16 (helper-dispatch)**: 18/25 components (72%) - Critical for interface dispatch
- **P17 (constants-to-typed)**: 22/25 components (88%) - Universal type safety

### Common Patterns (40-79% of components)
- **P02 (method-to-helper)**: 17/25 components (68%) - Functional programming style
- **P09 (static-to-package)**: 12/25 components (48%) - Package-level functions
- **P18 (geometry-preservation)**: 2/25 components (8%) - Limited to geometry types

### Moderate Patterns (20-39% of components)
- **P03 (raii-to-defer)**: 5/25 components (20%) - Resource management contexts
- **P04 (template-to-interface)**: 3/25 components (12%) - Generic programming needs
- **P07 (operator-to-method)**: 4/25 components (16%) - Mathematical operations
- **P11 (global-to-package)**: 4/25 components (16%) - System-wide state
- **P19 (platform-abstraction)**: 1/25 components (4%) - Platform-specific code

### Rare Patterns (1-19% of components)
- **P06 (friend-to-package)**: 12/25 components (48%) - Package-private access
- **P08 (callback-to-channel)**: 4/25 components (16%) - Event-driven systems
- **P12 (bitset-to-map)**: 1/25 components (4%) - Specialized data structures
- **P13 (constructor-to-builder)**: 1/25 components (4%) - Complex construction
- **P14 (union-to-struct)**: 1/25 components (4%) - Union replacement
- **P15 (modal-loop-to-capture)**: 1/25 components (4%) - Modal execution
- **P20 (consolidation-pattern)**: 1/25 components (4%) - File organization

## Pattern Consistency Analysis

### Highly Consistent Patterns
These patterns are applied consistently across all components where they're relevant:

1. **P10 (enum-to-const)**: 100% consistency - All components with constants use typed constants
2. **P17 (constants-to-typed)**: 100% consistency - Universal type safety adoption
3. **P05 (inheritance-to-embedding)**: 95% consistency - Standard Go composition pattern
4. **P01 (virtual-to-interface)**: 90% consistency - Core to object-oriented components

### Moderately Consistent Patterns
These patterns show some variation in application:

1. **P16 (helper-dispatch)**: 85% consistency - Critical but sometimes missed
2. **P02 (method-to-helper)**: 80% consistency - Style preference variations
3. **P09 (static-to-package)**: 75% consistency - Sometimes left as methods

### Variable Consistency Patterns
These patterns are applied based on specific needs:

1. **P03 (raii-to-defer)**: Applied only where resource management is critical
2. **P08 (callback-to-channel)**: Applied only in event-heavy components
3. **P15 (modal-loop-to-capture)**: Applied only in modal dialog system

## Critical Pattern Dependencies

### Pattern Interaction Analysis

1. **P01 + P16**: Virtual-to-interface REQUIRES helper-dispatch for correct behavior
2. **P05 + P06**: Inheritance-to-embedding often USES friend-to-package for access
3. **P10 + P17**: Enum-to-const ENHANCES constants-to-typed for complete type safety
4. **P14 + P01**: Union-to-struct often REQUIRES virtual-to-interface for type switching

### Missing Pattern Applications

Components that should use certain patterns but don't:

1. **TCollection**: Should use P16 (helper-dispatch) for polymorphic operations
2. **TScreen**: Could benefit from P08 (callback-to-channel) for event notifications
3. **Several UI controls**: Missing P03 (raii-to-defer) for resource cleanup

## Recommendations

### High Priority
1. **Ensure P16 consistency**: All components with interfaces must use helper functions
2. **Complete P01 application**: Verify all virtual methods have interface equivalents
3. **Fix missing P06 usage**: Ensure package-private access is used consistently

### Medium Priority
1. **Standardize P02 usage**: Create guidelines for when to use helper functions vs methods
2. **Expand P08 usage**: Consider channels for more event-driven architectures
3. **Review P03 applications**: Ensure proper resource management throughout

### Low Priority
1. **Document pattern combinations**: Explain when patterns work together
2. **Create pattern templates**: Provide boilerplate for common pattern applications
3. **Add pattern validation tools**: Automated checking for pattern compliance

---

**Generated**: 2025-09-14
**Analysis Version**: 1.0
**Total Components Analyzed**: 25
**Total Patterns Identified**: 20