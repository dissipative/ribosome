#!/bin/bash

# Find directories containing ".go" files with exported entities
dirs=$(find . -name "*.go" -exec grep -lE 'func \([^)]*[A-Z][^)]*\)|func [A-Z]|type [A-Z]' {} \; | xargs -n 1 dirname | sort -u)

for dir in $dirs
do
  echo "Directory: $dir"
  go doc -all "$dir" 2>&1
  echo ""
done