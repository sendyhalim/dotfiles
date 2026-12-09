#!/bin/bash
# Puts these dotfiles in place on this laptop. Safe to run again.
#
# It does three things:
#   1. Installs Go when Go is missing.
#   2. Builds dotfilesctl, the Go program in cmd/dotfilesctl and internal/setup, and saves it as
#      ~/.local/bin/dotfilesctl. That folder is on the PATH (zsh/paths.zsh adds it), so after
#      this run `dotfilesctl` works from any folder.
#   3. Runs `dotfilesctl install`, which puts in place whatever is missing.
#
# Afterwards, from any folder:
#   dotfilesctl healthcheck  only look, and report what is missing; changes nothing
#   dotfilesctl install      put in place whatever is missing
#
# Run this script again after changing the Go code: dotfilesctl is only built here, so until
# then `dotfilesctl` still runs the old code. The unit tests run with: go test ./...
#
# The display layout watcher is this same program, kept running by a background service. After a
# rebuild it still runs the old code until you restart it:
#   systemctl --user restart display-layout-watcher

set -euo pipefail

REPOSITORY_DIR=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)

PROGRAM_DIR="$HOME/.local/bin"
PROGRAM_PATH="$PROGRAM_DIR/dotfilesctl"

install_go() {
    echo "Go is not installed. Installing it, because dotfilesctl is written in Go."

    if command -v apt-get >/dev/null; then
        # `apt-get update` reports an error when even one package source is broken. The other
        # sources are still updated, so the install below is tried anyway.
        if ! sudo apt-get update; then
            echo "Warning: apt-get update reported an error. Trying to install Go anyway." >&2
        fi

        sudo apt-get install -y golang-go

        return
    fi

    if command -v brew >/dev/null; then
        brew install go

        return
    fi

    echo "Stopped: Go is not installed, and neither apt-get nor Homebrew is here to install it." >&2
    echo "Install Go from https://go.dev/dl/ and run this again." >&2

    exit 1
}

if ! command -v go >/dev/null; then
    install_go
fi

mkdir -p "$PROGRAM_DIR"

# -ldflags "-X ..." writes this repository's folder into the program while building it. That is
# how `dotfilesctl` finds the repository when it is run from another folder.
#
# The program is built under a temporary name and then moved into place. The display layout
# watcher service runs this same program all day, and Linux refuses to write into a program
# file that is running ("Text file busy"). Moving a new file over it is allowed: the running
# watcher keeps the old program until it is restarted.
(
    cd "$REPOSITORY_DIR"
    go build \
        -ldflags "-X 'main.defaultRepositoryDirectory=$REPOSITORY_DIR'" \
        -o "$PROGRAM_PATH.new" \
        ./cmd/dotfilesctl
)
mv -f "$PROGRAM_PATH.new" "$PROGRAM_PATH"
echo "Built $PROGRAM_PATH"

# A new laptop gets ~/.local/bin on its PATH from zsh/paths.zsh, but only in a terminal opened
# after this first run.
if ! command -v dotfilesctl >/dev/null; then
    echo "Note: $PROGRAM_DIR is not on your PATH yet. Open a new terminal to run \`dotfilesctl\`."
fi

exec "$PROGRAM_PATH" install
