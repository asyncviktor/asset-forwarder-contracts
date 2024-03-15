#!/usr/bin/env bash

echo ">> Building contracts"

# rustup default 1.69.0
required_version="1.69.0" # always this

installed_version=$(cargo --version | awk '{print $2}')

if [[ "$installed_version" == $required_version* ]]; then
  echo "Cargo version $installed_version is valid."
else 
  echo "Cargo version $installed_version is not valid. Please install the version $required_version"
  exit 1
fi

rm -rf artifacts
mkdir artifacts

RUSTFLAGS='-C target-feature=-crt-static -C link-arg=-nostartfiles -C link-arg=-Wl,--no-entry'
rustup target add wasm32-unknown-unknown
cargo build --all --target wasm32-unknown-unknown --release

cp -r target/wasm32-unknown-unknown/release/*.wasm artifacts/
