# qsd77 — technical documentation

> Looking to install or use qsd77? See the [root README](../README.md) instead.

qsd77 is a cli tool built with go for Utumno (and other Quickshell configs).

> **Note:** [quickshell-d77](https://github.com/dani-77/quickshell-d77) is archived —
> [Utumno](https://github.com/dani-77/utumno) superseded it and now carries everything it
> had (dashboard, music picker and greeter included). qsd77 now targets Utumno by
> default; for an existing quickshell-d77 setup, add `-c quickshell-d77`.

## How to

```
git clone https://github.com/dani-77/qsd77.git ~/qsd77

cd ~/qsd77

go build

sudo install qsd77 /usr/bin/
```

Or simply:

```
sudo make install
```

To uninstall:

```
sudo make uninstall
```

Autocompletions for bash, fish and zsh can be generated:

```
qsd77 completion bash
```

## Usage

qsd77 dashboard -> calls the dashboard

qsd77 launcher -> calls the launcher menu

qsd77 locker -> lock the screen

qsd77 ollama -> calls the ollama chat popup

qsd77 run [config] -> launches a quickshell config directly (defaults to -c/--config), instead of sending an IPC call to an already-running instance

qsd77 session -> calls the session menu

qsd77 wallpaper -> calls wallpaper selection

### Choosing a shell/config

All commands accept a `-c`/`--config` flag to target a specific quickshell
config (defaults to `utumno`):

```
qsd77 launcher -c quickshell-d77
```

### Hypocrisy

`-c hypocrisy` runs `hypocrisy TARGET ACTION` instead of `qs ipc call`, and exits with
its code. These names are translated; anything else is passed on as it is:

| qsd77 | runs |
|---|---|
| `locker` | `amorphis --backend x11`, or `wayland` with `WAYLAND_DISPLAY` set |
| `ollama` | nothing: it fails, as there is no AI chat |
| `ipc call osd volumeUp`, `volumeDown`, `volumeMuteToggle`, `showVolume` | `hypocrisy volume up`, `down`, `mute`, `show` |
| `ipc call osd brightnessUp`, `brightnessDown`, `showBrightness` | `hypocrisy brightness up`, `down`, `show` |
| `ipc call musicpicker toggle`, `open`, `close` | `hypocrisy music toggle`, `open`, `close` |

### Raw IPC passthrough

For any IPC target/action not wrapped by a named command, use `ipc call`
directly, same as `qs ipc call ...`:

```
qsd77 ipc call launcher toggle
qsd77 ipc call session open somearg -c quickshell-d77
```

Enjoy
