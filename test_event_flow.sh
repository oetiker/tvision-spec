#!/bin/bash
# Test event flow from StatusLine to TProgram

echo "Testing event flow fix..."
echo "This will run the demo and you should:"
echo "1. Press Alt-X to trigger exit via StatusLine"
echo "2. Check debug.log for proper event routing"
echo ""
echo "Starting demo (will timeout in 5 seconds)..."

cd demo
rm -f debug.log
TVISION_DEBUG=1 timeout 5 ./demo || true

echo ""
echo "Checking debug.log for event flow..."
echo ""

# Check if InsertView properly set owners
echo "=== Checking InsertView owner setting ==="
grep "InsertView: Inserted" debug.log | head -5

echo ""
echo "=== Checking StatusLine event generation ==="
grep "StatusLine: Matched! Generating command" debug.log | head -3

echo ""
echo "=== Checking PutEvent forwarding ==="
grep "PutEvent: Forwarding event" debug.log | head -3

echo ""
echo "=== Checking if TProgram.PutEvent was called ==="
grep "TProgram.PutEvent: Setting pending" debug.log | head -3

echo ""
echo "=== Checking if TProgram.HandleEvent received CmQuit ==="
grep "TProgram.HandleEvent:.*CmQuit" debug.log | head -3

echo ""
echo "=== Summary ==="
if grep -q "TProgram.PutEvent: Setting pending.*Command=1" debug.log; then
    echo "✓ SUCCESS: Event reached TProgram.PutEvent!"
else
    echo "✗ FAILED: Event did not reach TProgram.PutEvent"
fi

if grep -q "TProgram.HandleEvent: Processing CmQuit" debug.log; then
    echo "✓ SUCCESS: CmQuit command was processed!"
else
    echo "✗ FAILED: CmQuit command was not processed"
fi