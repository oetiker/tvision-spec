#!/bin/bash
# Convert test files from helper functions to method calls

echo "Converting InsertView(group, view) to group.Insert(view)..."
perl -pi -e 's/InsertView\(([^,]+),\s*([^)]+)\)/$1.Insert($2)/g' *_test.go

echo "Converting DrawView(view) to view.DrawView()..."
perl -pi -e 's/DrawView\(([^)]+)\)/$1.DrawView()/g' *_test.go

echo "Converting ExecView(group, view) to group.ExecView(view)..."
perl -pi -e 's/ExecView\(([^,]+),\s*([^)]+)\)/$1.ExecView($2)/g' *_test.go

echo "Converting MakeFirst(view) to view.MakeFirst()..."
perl -pi -e 's/MakeFirst\(([^)]+)\)/$1.MakeFirst()/g' *_test.go

echo "Converting PutInFrontOf(view, target) to view.PutInFrontOf(target)..."
perl -pi -e 's/PutInFrontOf\(([^,]+),\s*([^)]+)\)/$1.PutInFrontOf($2)/g' *_test.go

echo "Done!"
