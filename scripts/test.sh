#!/usr/bin/env bash
set -euo pipefail

export GOCACHE="${GOCACHE:-$(pwd)/.gocache}"

go test ./...
