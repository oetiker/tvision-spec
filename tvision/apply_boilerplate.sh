#!/bin/bash

# Script to apply boilerplate to a specific type in a Go file
# Usage: ./apply_boilerplate.sh <file> <type> <receiver>

FILE=$1
TYPE=$2
RECEIVER=$3

# Generate the boilerplate text for this type
BOILERPLATE=$(cat << EOF

// Focus implements TView interface
func ($RECEIVER *$TYPE) Focus() bool {
	return ${RECEIVER}.focusHelper($RECEIVER)
}

// Locate implements TView interface
func ($RECEIVER *$TYPE) Locate(bounds TRect) {
	${RECEIVER}.locateHelper($RECEIVER, bounds)
}

// DragView implements TView interface
func ($RECEIVER *$TYPE) DragView(event *TEvent, mode byte, limits TRect, minSize, maxSize TPoint) {
	${RECEIVER}.dragViewHelper($RECEIVER, event, mode, limits, minSize, maxSize)
}

// Show implements TView interface
func ($RECEIVER *$TYPE) Show() {
	${RECEIVER}.showHelper($RECEIVER)
}

// Hide implements TView interface
func ($RECEIVER *$TYPE) Hide() {
	${RECEIVER}.hideHelper($RECEIVER)
}

// BlockCursor implements TView interface
func ($RECEIVER *$TYPE) BlockCursor() {
	${RECEIVER}.blockCursorHelper($RECEIVER)
}

// NormalCursor implements TView interface
func ($RECEIVER *$TYPE) NormalCursor() {
	${RECEIVER}.normalCursorHelper($RECEIVER)
}

// ShutDown implements TView interface
func ($RECEIVER *$TYPE) ShutDown() {
	${RECEIVER}.shutDownHelper($RECEIVER)
}
EOF
)

echo "Boilerplate for $TYPE in $FILE:"
echo "$BOILERPLATE"