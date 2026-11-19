# Arandu — MAGI gate around the native Taskfile gate.
set shell := ["bash", "-euo", "pipefail", "-c"]

# The MAGI CLI lives in the OpenCode bin directory.
export PATH := env_var("HOME") + "/.config/opencode/bin:" + env_var("PATH")

# The product gate is `task verify`; MAGI checks the range first.
magi-gate:
    magi gate --command "just verify-core"

verify-core:
    nix shell nixpkgs#go nixpkgs#go-task nixpkgs#golangci-lint -c task verify

verify: magi-gate
