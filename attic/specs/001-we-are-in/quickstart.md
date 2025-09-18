# Quick Start: TVision Go Idiomatic Migration

## Prerequisites
- Go 1.19 or later
- TVision Go port source code
- Terminal with Unicode support

## Migration Validation Steps

### Step 1: Verify Core Types
```bash
# Build the new core types
go build ./tvision/...

# Run core type tests
go test ./tvision/core/... -v
```

Expected: All tests pass, no Self pointer references

### Step 2: Test Simple Component
```bash
# Test a migrated button component
go test ./tvision/views/button_test.go -v

# Verify no Self assignments
grep -r "Self\s*=" ./tvision/views/button.go
```

Expected: No matches for Self assignment

### Step 3: Test Event Capture Stack
```bash
# Run capture stack tests
go test ./tvision/app/capture_test.go -v

# Test nested modal scenario
go run examples/nested_modals.go
```

Expected: 
- Modals stack properly
- ESC closes top modal only
- No blocking event loops

### Step 4: Test Menu in Modal
```bash
# Run menu-in-modal example
go run examples/menu_in_modal.go
```

Expected:
- Menu activates within modal
- Menu closes returns to modal
- Modal remains active

### Step 5: Test Drag Operations
```bash
# Run drag operation example
go run examples/drag_drop.go
```

Expected:
- Drag starts on mouse down
- Updates during mouse move
- Completes on mouse up
- No event loop blocking

### Step 6: Run Visual Tests
```bash
# Run all visual tests
go test ./tests/visual/... -v

# Compare before/after screenshots
diff -r tests/visual/golden tests/visual/output
```

Expected: No visual differences

### Step 7: Test Demo Applications
```bash
# Run each demo app
for demo in demos/*; do
    echo "Testing $demo..."
    go run "$demo/main.go" --test-mode
done
```

Expected: All demos function correctly

## Validation Checklist

- [ ] No Self pointer references in code
- [ ] Single event loop running
- [ ] Capture stack push/pop working
- [ ] Nested captures functioning
- [ ] View removal cleans captures
- [ ] All visual tests pass
- [ ] All demos working
- [ ] No performance regression

## Common Issues & Solutions

### Issue: Interface not satisfied
```
cannot use &TButton{} (type *TButton) as type TView
```
**Solution**: Ensure all interface methods have pointer receivers

### Issue: Capture stack leak
```
panic: capture stack not empty at shutdown
```
**Solution**: Check all PopCapture() calls match PushCapture()

### Issue: Event not reaching component
```
Component not receiving keyboard events
```
**Solution**: Check capture stack - may have stale capture

### Issue: View initialization panic
```
panic: nil pointer dereference in TViewCore
```
**Solution**: Initialize embedded TViewCore properly in constructor

## Performance Validation

```bash
# Run benchmarks
go test -bench=. ./tvision/... > bench_new.txt

# Compare with baseline
benchcmp bench_old.txt bench_new.txt
```

Expected: Similar or better performance

## Migration Verification Script

```bash
#!/bin/bash
# verify_migration.sh

echo "Checking for Self references..."
if grep -r "Self\s*[:=]" ./tvision/; then
    echo "ERROR: Self references found"
    exit 1
fi

echo "Running tests..."
if ! go test ./tvision/... -v; then
    echo "ERROR: Tests failed"
    exit 1
fi

echo "Checking visual tests..."
if ! go test ./tests/visual/... -v; then
    echo "ERROR: Visual tests failed"
    exit 1
fi

echo "Migration verification PASSED"
```

## Next Steps

After successful validation:

1. Update documentation
2. Tag release version
3. Update changelog
4. Notify users of breaking changes
5. Provide migration guide for applications using TVision