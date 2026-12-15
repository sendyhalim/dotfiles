## What?
This repo contains my personal configurations for several apps
- Neovim / Vim
- Slate
- Spacemacs
- Tmux
- ZSH
- iTerm2

<img width="800" alt="Terminal preview 1" src="https://raw.githubusercontent.com/sendyhalim/dotfiles/master/resources//screenshots/preview-1.png">
<img width="800" alt="Terminal preview 2" src="https://raw.githubusercontent.com/sendyhalim/dotfiles/master/resources//screenshots/preview-2.png">

## Installation
```
git clone https://github.com/sendyhalim/dotfiles
cd dotfiles
./install.sh                   # builds dotfilesctl, then only reports what an install would do
./install.sh --dry-run=false   # really installs
```

`./install.sh` installs Go when it is missing, builds `dotfilesctl` (a small Go program in this
repository) into `~/.local/bin/dotfilesctl`, and runs `dotfilesctl install` with the options you
gave it.

An install is a dry run by default: it only reports what it would do, and changes nothing. Read
the report, then run it again with `--dry-run=false` to really install. That is safe to run
again: it only puts in place what is missing. Write the option with the `=`; a separate
`--dry-run false` is not understood.

After that first run, `dotfilesctl` works from any folder:
```
dotfilesctl healthcheck               # only looks and reports what is missing; changes nothing
dotfilesctl install                   # the same report, as a dry run of install; changes nothing
dotfilesctl install --dry-run=false   # puts in place whatever is missing
dotfilesctl --help                    # the commands, and which build this program is
```

The last line of `dotfilesctl --help` says which build the program is, for example
`Build: commit 6878f91, built on 2026-12-09 14:03 +0700`: the commit it was built from, and when
`./install.sh` built it. It adds `plus uncommitted changes` after the commit when the code had
changes that were not committed yet at build time. On a terminal the line is highlighted.

How to read the report:

- `[ok]`: already in place.
- `[installed]`: was missing, and `install --dry-run=false` put it in place just now.
- `[missing]`: not in place. `install --dry-run=false` puts it in place.
- `[blocked]`: not in place, and `install` will not touch it, because something is in the way
  that only you can clear. The line says what to do. The cases are:
  - a real file or folder sits where a link or folder should be created;
  - the keys of a window shortcut are already used by another GNOME shortcut. The line names
    that shortcut;
  - a step `dotfilesctl` cannot do for you, such as installing Homebrew.
- `[skipped]`: cannot be checked right now, and that is expected.
- `[failed]`: the check itself broke, or `install` tried and the item is still not in place.

`install` runs the same checks before it changes anything, so it never replaces a real file and
never takes keys away from another shortcut.

Run `./install.sh` again after changing the Go code, so `dotfilesctl` is built again.

To run the unit tests:
```
go test ./...
```

### How the Go code is laid out
Three layers. Each one only uses the layer below it.

| Layer | Folder | What it does |
|---|---|---|
| Protocol | `cmd/dotfilesctl` | Reads the command line, prints the results, picks the exit code. |
| Service | `internal/setup`, `internal/displaylayout` | The rules: what must be installed, and where each screen goes. Never touches the machine itself; it only calls interfaces. |
| Data | `internal/system` | The only code that touches the machine: files, `apt-get`, `git`, `systemctl`, GNOME. |

`internal/model` holds the plain data types the service and data layers share.

### Display layout watcher (Linux with GNOME only)
A background service that puts the external monitor above the laptop screen, and makes it the
primary screen (the one with the top bar and the dock), each time a monitor is plugged in. GNOME
saves a layout per exact monitor, so another unit of the same model (for example the monitor on
another desk) would start from the default layout again. The watcher gives every external monitor
the same layout instead.

- It only acts on one laptop screen plus one external monitor. With two external monitors, a
  closed lid or mirrored screens it leaves the layout alone.
- To keep the laptop screen primary with some monitor, add that monitor's model to
  `linux/display-layout-watcher/laptop-primary-monitors.json`. The list is empty at first. Plug
  the monitor in, run `gdctl show`, and copy its Vendor and Product:
  ```json
  {
    "monitors": [
      { "vendor": "XMI", "product": "Mi Monitor", "note": "The monitors at work." }
    ]
  }
  ```
  `"note"` is optional free text. The monitor still goes above the laptop screen; only the
  primary screen changes. Every unit of that model matches, whatever its serial number.
- The service runs `dotfilesctl watch-display-layout`. It talks to GNOME over D-Bus with the Go
  module `github.com/godbus/dbus/v5`. That module and `golang.org/x/sys`, which it needs, are the
  only code from outside Go's standard library. The first build downloads both.
- To see what it would do right now, without changing anything:
  `dotfilesctl watch-display-layout --dry-run`
- The watcher reads the list once, when it starts. After changing the list, restart it:
  `systemctl --user restart display-layout-watcher`
- After changing the Go code, run `./install.sh` and restart it the same way.
- Read its log with `journalctl --user -u display-layout-watcher`.

### A phone on a USB cable does not become the internet (Linux with NetworkManager)
A phone with USB tethering (an iPhone's Personal Hotspot, Android's USB tethering) shows up as a
wired network. By default NetworkManager creates a "Wired connection N" for it that connects by
itself, so the laptop starts using the phone's mobile data just because the phone is charging.

`dotfilesctl install --dry-run=false` copies
`linux/network-manager/dotfiles-no-auto-connect-phone.conf` to
`/etc/NetworkManager/conf.d/` (with sudo) and makes NetworkManager read its settings again. After
that, NetworkManager creates no automatic connection for an iPhone (driver `ipheth`) or an Android
phone (driver `rndis_host`). USB network adapters and docks use other drivers, so they still
connect by themselves.

- To use the phone's internet on purpose, connect it by hand: Settings > Network, or
  `nmcli device connect <device>` (`nmcli device` lists the devices).
- A phone that was plugged in before the install may still have its "Wired connection N". It goes
  away when the phone is unplugged, or when the laptop restarts.
- The file in `/etc` is a copy. After changing the one in this repository, install again;
  until then `dotfilesctl healthcheck` reports it as `[missing]`.
- An Android phone whose `nmcli -f GENERAL.DRIVER device show` prints another driver (newer
  phones may use `cdc_ncm`) is not covered. Add `driver:<that driver>` to the file. `cdc_ncm` is
  left out on purpose: some USB network adapters and docks use it too.
- To undo it: `sudo rm /etc/NetworkManager/conf.d/dotfiles-no-auto-connect-phone.conf` and
  `sudo nmcli general reload conf`.

## Window shortcuts
The keys that move a window to another monitor are the same on macOS and on Linux with GNOME. On
Linux, Super (the Windows key) takes the place of Cmd. The other window keys still differ between
the two systems.

- Move the window to another monitor. The arrow key is the direction the window goes:
  - To the monitor above: `Cmd+Ctrl+Alt+Up` on macOS, `Super+Ctrl+Alt+Up` on Linux.
  - To the monitor below: `Cmd+Ctrl+Alt+Down` on macOS, `Super+Ctrl+Alt+Down` on Linux.
  - To the monitor on the left: `Cmd+Ctrl+Alt+Left` on macOS, `Super+Ctrl+Alt+Left` on Linux.
  - To the monitor on the right: `Cmd+Ctrl+Alt+Right` on macOS, `Super+Ctrl+Alt+Right` on Linux.
  - When there is no monitor in that direction, the window stays where it is. A monitor is in a
    direction only when it lines up with the current one on that side, so a monitor placed
    purely diagonally gets no key. With the layout of the display layout watcher, the external
    monitor sits above the laptop screen, so Up and Down are the two keys that move a window
    there.
  - On Linux, GNOME's own `Super+Shift+arrow` keys keep working.
- Push the window to the left half or the right half of its monitor:
  - macOS: `Cmd+Ctrl+Left`, `Cmd+Ctrl+Right`.
  - Linux: `Super+Left`, `Super+Right`. These are Ubuntu's own keys; this repository does not
    set them.
- Push the window to the top half or the bottom half of its monitor:
  - macOS: `Cmd+Ctrl+Up`, `Cmd+Ctrl+Down`.
  - Linux: Ubuntu only has number pad keys for this (`Super+8` and `Super+2` on the number pad),
    so a laptop keyboard has none. This repository does not set them.
- Make the window fill its monitor:
  - macOS: `Cmd+Ctrl+M`.
  - Linux: `Super+Up`. This is Ubuntu's own key; this repository does not set it.

Where the keys are set:

- macOS: `macos/hammerspoon.lua`, read by [Hammerspoon](https://www.hammerspoon.org).
- Linux: `dotfilesctl install --dry-run=false` adds the four "move to another monitor" keys to
  GNOME's own shortcuts. Nothing extra is installed. To remove them again:
  ```
  gsettings reset org.gnome.desktop.wm.keybindings move-to-monitor-up
  gsettings reset org.gnome.desktop.wm.keybindings move-to-monitor-down
  gsettings reset org.gnome.desktop.wm.keybindings move-to-monitor-left
  gsettings reset org.gnome.desktop.wm.keybindings move-to-monitor-right
  ```
  The next `dotfilesctl install --dry-run=false` adds them back, and until then
  `dotfilesctl healthcheck` reports them as missing.

A laptop that installed these keys before they followed the arrow direction still has
`Super+Ctrl+Alt+Left` set for "the monitor above" and `Super+Ctrl+Alt+Right` for "the monitor
below". `dotfilesctl install` then reports the Left and Right keys as `[blocked]`, because it
never takes keys away from another shortcut. Run the first two `gsettings reset` lines above once
to free them, then install again.

## License
MIT :beers:

