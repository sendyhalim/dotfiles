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
./install.sh
```

`./install.sh` installs Go when it is missing, builds `dotfilesctl` (a small Go program in this
repository) into `~/.local/bin/dotfilesctl`, and runs `dotfilesctl install`. Running it again is
safe: it only puts in place what is missing.

After that first run, `dotfilesctl` works from any folder:
```
dotfilesctl healthcheck   # only looks and reports what is missing; changes nothing
dotfilesctl install       # puts in place whatever is missing
```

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

## Window shortcuts
The keys that move a window to another monitor are the same on macOS and on Linux with GNOME. On
Linux, Super (the Windows key) takes the place of Cmd. The other window keys still differ between
the two systems.

- Move the window to another monitor:
  - macOS: `Cmd+Ctrl+Alt+Left` moves it to the previous monitor, `Cmd+Ctrl+Alt+Right` to the next.
  - Linux: `Super+Ctrl+Alt+Left` moves it to the monitor above, `Super+Ctrl+Alt+Right` to the
    monitor below. This fits the layout of the display layout watcher: the external monitor sits
    above the laptop screen. GNOME's own `Super+Shift+Up` and `Super+Shift+Down` keep working.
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
- Linux: `dotfilesctl install` adds the two "move to another monitor" keys to GNOME's own
  shortcuts. Nothing extra is installed. To remove them again:
  ```
  gsettings reset org.gnome.desktop.wm.keybindings move-to-monitor-up
  gsettings reset org.gnome.desktop.wm.keybindings move-to-monitor-down
  ```
  The next `dotfilesctl install` or `./install.sh` adds them back, and until then
  `dotfilesctl healthcheck` reports them as missing.

## License
MIT :beers:

