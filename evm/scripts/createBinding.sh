#!/usr/bin/env bash
# Copyright 2020 ChainSafe Systems
# SPDX-License-Identifier: LGPL-3.0-only


set -e

base_path="./artifacts/bindings"
BIN_DIR="$base_path/bin"
ABI_DIR="$base_path/abi"
RUNTIME_DIR="$base_path/runtime"
GO_DIR="$base_path/go"

echo "Generating json ABI and associated files..."
rm -rf out
forge compile --extra-output abi
./scripts/compileAbiBin.js

# BUILD_PATH="./artifacts/bindings"
# ABI_PATH="$BUILD_PATH/abi"
# BIN_PATH="$BUILD_PATH/bin"
# RUNTIME_PATH="$BUILD_PATH/runtime"
# FOUNDARY_PATH="./artifacts/foundry"

# # Remove old build
# rm -rf "$BUILD_PATH"

# # Create necessary directories
# mkdir -p "$ABI_PATH" "$BIN_PATH" "$RUNTIME_PATH"

# # Loop through all files in the foundry directory
# find "$FOUNDARY_PATH" -type f -name "*.json" | while read -r file; do
#     # Get basename without the extension
#     basename=$(basename "$(dirname "$file")")

#     # Read ABI and bytecode from the JSON file
#     abi=$(jq -c '.abi' "$file")
#     bytecode=$(jq -r '.bytecode.object' "$file")

#     # Skip if ABI is empty or bytecode is null
#     if [[ "$abi" == "[]" || -z "$bytecode" || "$bytecode" == "null" ]]; then
#         continue
#     fi

#     # Write ABI, binary, and runtime JSON files
#     echo "$abi" > "$ABI_PATH/$basename.abi"
#     echo "$bytecode" > "$BIN_PATH/$basename.bin"
#     jq -n --argjson abi "$abi" --arg bytecode "$bytecode" '{abi: $abi, bytecode: $bytecode}' > "$RUNTIME_PATH/$basename.json"
# done

# Remove old bin and abi
echo "Removing old builds..."
mkdir $GO_DIR

for file in "$BIN_DIR"/*.bin
do
    base=`basename $file`
    value="${base%.*}"
    echo Compiling file $value from path $file

    # Create the go package directory
    mkdir $GO_DIR/$value

    # Build the go package
    abigen --abi $ABI_DIR/${value}.abi --pkg $value --type $value --bin $BIN_DIR/${value}.bin --out $GO_DIR/$value/$value.go
done
