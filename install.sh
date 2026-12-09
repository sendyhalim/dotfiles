#!/bin/bash
# Builds dotfilesctl and reports what is missing on this laptop. With --dry-run=false it also
# puts these dotfiles in place. Safe to run again.
#
# It does three things:
#   1. Installs Go when Go is missing.
#   2. Builds dotfilesctl, the Go program in cmd/dotfilesctl and internal/setup, and saves it as
#      ~/.local/bin/dotfilesctl. That folder is on the PATH (zsh/paths.zsh adds it) once the
#      zsh config is linked, so after a real install `dotfilesctl` works from any folder.
#   3. Runs `dotfilesctl install` with the options this script was given. By default that is a
#      dry run: it only reports what is missing or blocked, and changes nothing. To really put
#      in place whatever is missing, run: ./install.sh --dry-run=false
#
# Afterwards, from any folder:
#   dotfilesctl healthcheck  only look, and report what is missing; changes nothing
#   dotfilesctl install      only report what an install would do; changes nothing
#   dotfilesctl install --dry-run=false
#                            put in place whatever is missing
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

# -ldflags "-X ..." writes two facts into the program while building it:
# - This repository's folder. That is how `dotfilesctl` finds the repository when it is run from
#   another folder.
# - The time of this build, for example "2026-12-09 14:03 +0700". `dotfilesctl --help` shows it.
#
# The program is built under a temporary name and then moved into place. The display layout
# watcher service runs this same program all day, and Linux refuses to write into a program
# file that is running ("Text file busy"). Moving a new file over it is allowed: the running
# watcher keeps the old program until it is restarted.
BUILD_TIME="$(date '+%Y-%m-%d %H:%M %z')"
REPOSITORY_FLAG="-X 'main.defaultRepositoryDirectory=$REPOSITORY_DIR'"
BUILD_TIME_FLAG="-X 'main.buildTime=$BUILD_TIME'"

(
    cd "$REPOSITORY_DIR"
    go build \
        -ldflags "$REPOSITORY_FLAG $BUILD_TIME_FLAG" \
        -o "$PROGRAM_PATH.new" \
        ./cmd/dotfilesctl
)
mv -f "$PROGRAM_PATH.new" "$PROGRAM_PATH"
echo "Built $PROGRAM_PATH"

# A new laptop gets ~/.local/bin on its PATH from zsh/paths.zsh. That only works once a real
# install has linked the zsh config, and then only in a terminal opened afterwards. Until then
# this script is the way to run dotfilesctl.
if ! command -v dotfilesctl >/dev/null; then
    echo "Note: $PROGRAM_DIR is not on your PATH yet, so \`dotfilesctl\` is not found by name."
    echo "To really install, run: ./install.sh --dry-run=false"
    echo "After that, open a new terminal to run \`dotfilesctl\` from any folder."
fi

# "$@" hands this script's own options on, for example --dry-run=false.
exec "$PROGRAM_PATH" install "$@"
