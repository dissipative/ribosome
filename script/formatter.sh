#!/bin/bash

echo "# Package ribosome exports"

in_code_block=0
buffer=""

while IFS= read -r line; do
    if [[ $line =~ ^(Directory|FUNCTIONS|TYPES|CONSTANTS|VARIABLES) ]]; then
        if (( in_code_block == 1 )); then
            if [[ -n $buffer ]]; then
                echo '```go'
                echo "$buffer"
                echo '```'
            fi
            buffer=""
            in_code_block=0
        fi
        if [[ $line == Directory* ]]; then
            echo "## $line"
        else
            echo "### $line"
        fi
    elif [[ $line =~ ^(func |type |var |const ) ]]; then
        if (( in_code_block == 0 )); then
            in_code_block=1
        fi
        buffer+="$line"$'\n'
    elif [[ $line == '' && $in_code_block == 1 ]]; then
        if [[ -n $buffer ]]; then
            echo '```go'
            echo "$buffer"
            echo '```'
        fi
        buffer=""
        in_code_block=0
    else
        buffer+="$line"$'\n'
    fi
done

if (( in_code_block == 1 )) && [[ -n $buffer ]]; then
    echo '```go'
    echo "$buffer"
    echo '```'
fi