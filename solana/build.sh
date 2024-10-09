# rustup override set 1.76.0
# rustup toolchain list
# rustup toolchain install <toolchain_name>

# https://solana.stackexchange.com/questions/10273/compiling-and-testing-solana-programs-on-apple-silicon-m1-m2-m3/10274#10274
# rustup target add x86_64-apple-darwin

# Build Issue
# https://solana.stackexchange.com/questions/9930/error-package-solana-program-v1-18-1-cannot-be-built-because-it-requires-rust

cargo build-bpf --manifest-path=Cargo.toml --bpf-out-dir=dist/
