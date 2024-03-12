

cd contracts
cd asset-forwarder
cargo contract build --release
cd ../lp-token
cargo contract build --release
cd ../token
cargo contract build --release
cd ../message-handler
cargo contract build --release

# docker run --rm -it -v $(pwd) paritytech/contracts-ci-linux \
#   cargo contract build --manifest-path=/Cargo.toml