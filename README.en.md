<div align="center">

[日本語](README.md) | **English**

# takibi-cli

**A terminal campfire that shows how busy your computer is**

The more memory you use, the bigger the fire. The busier your CPU, the more it sways and throws sparks.<br>
It also works as a Pomodoro timer.

<sub><i>Takibi</i> (焚き火) is Japanese for "campfire".</sub>

[![Version](https://img.shields.io/github/v/tag/moooda-dev/takibi-cli?label=version&color=orange)](https://github.com/moooda-dev/takibi-cli/releases)
[![Go version](https://img.shields.io/github/go-mod/go-version/moooda-dev/takibi-cli)](go.mod)
[![License](https://img.shields.io/github/license/moooda-dev/takibi-cli?color=blue)](LICENSE)

![A campfire under a starry sky, with CPU and memory usage and a per-app breakdown below](docs/watch.gif)

</div>

## Features

- **See your memory and CPU**: Read them from the fire or from the numbers. The top three apps are listed too.
- **Pomodoro timer**: Alternates between work and breaks, notifies you at each switch, and can be paused.
- **Nice to watch**: Simulated airflow makes the flames swirl and flicker, with stars, shooting stars, smoke, and sparks.
- **No setup**: There is no config file. Start it and press a key to change things.

**Contents**: [Installation](#installation) · [Getting started](#getting-started) · [Reading the fire](#reading-the-fire) · [Pomodoro](#pomodoro) · [Keys](#keys) · [Commands](#commands) · [Options](#options) · [Customization](#customization) · [Troubleshooting](#troubleshooting) · [How it works](#how-it-works) · [Contributing](#contributing) · [License](#license)

## Installation

You need [Go](https://go.dev/dl/) 1.26 or later.

```sh
go install github.com/moooda-dev/takibi-cli/cmd/takibi@latest
```

To run it from source:

```sh
git clone https://github.com/moooda-dev/takibi-cli.git
cd takibi-cli
go run ./cmd/takibi
```

### Requirements

| | |
|---|---|
| OS | Tested on macOS. Windows and Linux are covered by automated tests only, and have not been tried on a real machine yet |
| Window size | At least 40 columns × 14 rows. A larger window or a smaller font gives a more detailed fire |
| Color | A terminal with 24-bit color (true color), such as iTerm2, Ghostty, Windows Terminal, or the VS Code terminal |

## Getting started

```sh
takibi
```

It starts in watch mode, where you simply watch the fire. Try these keys first:

1. `w` changes how the firewood is stacked
2. `p` starts a Pomodoro. It asks for the work and break lengths; press Enter twice to keep the defaults
3. Space pauses the timer, and pressing it again resumes
4. `q` quits

To go straight into a Pomodoro with 25 minutes of work and 5-minute breaks:

```sh
takibi -mode pomodoro
```

## Reading the fire

### Memory: the size of the fire

The higher the usage, the bigger the fire. It starts turning red above 85%, and a `(low)` warning, meaning little memory is left, appears at 90%.

| 30% or less | 60% | 90% or more |
|:---:|:---:|:---:|
| ![A small fire](docs/memory-low.png) | ![A medium fire](docs/memory-mid.png) | ![A large, red fire](docs/memory-high.png) |

### CPU: sway and sparks

The busier the CPU, the harder the fire sways and the more sparks it throws. It is calmest at 10% or less and wildest at 70% or more. The size of the fire barely changes.

| Idle | Busy |
|:---:|:---:|
| ![A fire burning quietly](docs/cpu-calm.gif) | ![A fire swaying hard and throwing sparks](docs/cpu-busy.gif) |

### Numbers and breakdown

The bottom of the screen shows the usage and the top three apps. Press `m` to hide the breakdown.

```
CPU     35% | Browser 14% / Editor 9% / Chat 3%
Memory  62% | Browser 4.4GB / Editor 1.9GB / Chat 1.1GB
```

- Per-app CPU is a share of all cores combined, so 100% means every core is fully used. The numbers differ from Activity Monitor, where 100% means one core.
- The memory breakdown leaves out system processes and apps running with administrator privileges.

## Pomodoro

The Pomodoro Technique helps you stay focused by alternating between work and short breaks.

| Work | Break |
|:---:|:---:|
| ![A small campfire below the timer](docs/focus.gif) | ![A campfire filling the screen, with the time left below](docs/break.png) |
| The timer takes center stage and the fire stays small | The fire fills the screen and the time left moves to the bottom |

- At each switch you get an OS notification and a short sound, even if the campfire sound is off.
- `Work #3` means you are in your third work session. `3 done` means you have finished three.
- Work sessions you `skip` are not counted. The count resets when you quit.
- When you return to watch mode, the sessions you finished and your total work and break time appear in the top left for 12 seconds. Press any key to dismiss them. Nothing is shown if you finished no sessions and worked for less than a minute.

To start with different lengths:

```sh
takibi -work 50 -break 10
```

## Keys

| Key | Action |
|---|---|
| `:` | Enter a command |
| `p` | Switch between watch mode and Pomodoro |
| Space | Pause or resume the Pomodoro |
| `w` | Change the firewood stack (tipi ↔ yagura) |
| `s` | Turn the sound on or off |
| `n` | Show or hide the stars (watch mode) |
| `f` | Put the fire out or light it again (watch mode) |
| `t` | Turn the transparent background on or off |
| `m` | Show or hide the per-app breakdown |
| `q` / Ctrl+C | Quit |

## Commands

Press `:` to open the prompt at the bottom. Enter runs the command and Esc cancels.

| Command | Action |
|---|---|
| `watch` | Switch to watch mode |
| `pomodoro` | Ask for the lengths, then start a Pomodoro |
| `work 50` | Set work to 50 minutes. Restarts the countdown if you are working |
| `break 10` | Set breaks to 10 minutes. Restarts the countdown if you are on a break |
| `pause` | Pause or resume |
| `stop` | End the Pomodoro, return to watch mode, and show your results |
| `skip` | Switch between work and break right away |
| `firewood` | Change the firewood stack, or pick one with `firewood yagura` |
| `sound` | Toggle the sound, or set it with `sound off` |
| `notify` | Toggle notifications, or set them with `notify off` |
| `stars` | Toggle the stars, or set them with `stars off` |
| `fire` | Put the fire out or light it again, or set it with `fire off` (watch mode) |
| `transparent` | Toggle the transparent background, or set it with `transparent on` |
| `volume 50` | Set the volume (0–100) |
| `apps off` | Hide the per-app breakdown (`on` brings it back) |
| `help` | List the commands |
| `quit` | Quit |

You can also write times as `90s` or `1h30m`. If you type just `work`, it asks for the length.

## Options

Passing `-work` or `-break` starts a Pomodoro right away. You can also see the list with `takibi -help`.

| Option | Description | Default |
|---|---|---|
| `-mode` | `watch` or `pomodoro` | `watch` |
| `-work` | Work length. A plain number means minutes; `90s` and `1h30m` also work | `25` |
| `-break` | Break length, in the same format as `-work` | `5` |
| `-firewood` | Firewood stack: `tipi` (a cone) or `yagura` (a crisscross tower) | `tipi` |
| `-volume` | Volume from 0 to 100, where 0 is silent | `100` |
| `-notify` | Notify at each switch. Turn off with `-notify=false` | On |
| `-stars` | Show stars in watch mode. Hide with `-stars=false` | On |
| `-transparent` | Leave the background unpainted so your terminal's transparency or wallpaper shows through | Off (black) |
| `-sound` | The mp3 file to use as the campfire sound | `~/.config/takibi/fire.mp3` |

In v0.1.0, `work` and `-work` were called `focus` and `-focus`. The old names still work.

## Customization

### Putting out and lighting the fire

In watch mode, press `f` to put the fire out. The flames shrink, smoke rises, and the firewood collapses into ash. Press it again to stack new firewood, log by log, and light it. You can pick the stack with `w`. The CPU and memory numbers stay visible while the fire is out.

![The fire goes out, smoke rises, and the logs turn to ash. New logs are then stacked and lit](docs/fire.gif)

### Firewood

Switch with `w` or `:firewood`.

| `tipi` | `yagura` |
|:---:|:---:|
| ![Logs leaning together in a cone](docs/wood-tipi.png) | ![Logs stacked in a crisscross tower](docs/wood-yagura.png) |

### Campfire sound

No sound file is included. Put an mp3 you like here and it will play:

```sh
mkdir -p ~/.config/takibi
cp your-sound.mp3 ~/.config/takibi/fire.mp3
```

The end is blended into the beginning, so even a short clip loops smoothly. You can find sounds on sites like [Pixabay](https://pixabay.com/sound-effects/). Please check the site's terms of use.

### Transparent background

Make your terminal window translucent first, then press `t` or start with `-transparent`. How see-through it looks depends on your terminal's settings.

To keep the picture from looking dark and muddy, smoke, glow, and the Milky Way are not drawn in this mode.

### Tuning the fire

To change how the fire behaves, edit the numbers near the top of these files in `cmd/takibi`.

| File | What you can change |
|---|---|
| `fluid.go` | How fast the flames rise, how strongly they swirl |
| `fire.go` | Flicker, how easily the tips break off |
| `wind.go` | Wind strength, how much the flames stretch, how hard they sway when the CPU is busy |
| `cpu.go` | The CPU usage at which the fire is calmest and wildest |
| `sky.go` | Number and brightness of stars, the Milky Way, how fast the sky turns, how often shooting stars appear |
| `glow.go` | Glow, thickness of the smoke |

## Troubleshooting

<details>
<summary><b><code>takibi</code>: command not found</b></summary>

Add the directory where Go installs commands to your PATH. For zsh:

```sh
echo 'export PATH="$PATH:$(go env GOPATH)/bin"' >> ~/.zshrc
source ~/.zshrc
```

On Windows, try a terminal opened after you installed Go. If it still isn't found, add `%USERPROFILE%\go\bin` to the Path environment variable.

</details>

<details>
<summary><b>The colors are wrong, or it doesn't look like a fire</b></summary>

Your terminal may not support 24-bit color. Try iTerm2 or Ghostty, or Windows Terminal on Windows. If you are running it inside tmux or similar, try running it outside and compare.

</details>

<details>
<summary><b>The animation is choppy</b></summary>

A smaller window is lighter to draw. The frame rate also drops when other apps are using up the CPU; the breakdown at the bottom shows which ones.

</details>

<details>
<summary><b>Notifications don't appear (macOS)</b></summary>

They arrive as notifications from Script Editor. Check that Script Editor is allowed under System Settings → Notifications, and that Focus is off.

</details>

<details>
<summary><b>Notifications don't appear (Windows)</b></summary>

They arrive as notifications from Windows PowerShell. Check that it is allowed under Settings → System → Notifications, and that Do not disturb is off.

</details>

<details>
<summary><b>The campfire sound doesn't play</b></summary>

Check that `~/.config/takibi/fire.mp3` (`%USERPROFILE%\.config\takibi\fire.mp3` on Windows) exists. If it does, press `s` to turn the sound on, or raise the volume with `:volume 100`.

</details>

## How it works

```mermaid
flowchart LR
    M[Memory usage] --> S[Fire size and redness]
    C[CPU usage] --> W[Wind and sparks]
    S --> F[Simulate airflow]
    W --> F
    F --> D[Draw with half blocks]
```

- **Fire**: Airflow on a grid is simulated 24 times a second, using a method called Stable Fluids. Hot air rises, air is drawn in from the sides to fill the gap, and swirls form.
- **Drawing**: Each character is a `▀` whose text and background colors are set separately, giving two pixels stacked vertically. Only the parts that changed since the last frame are redrawn.
- **Memory breakdown**: On macOS, compressed memory is counted too. Looking at physical memory alone would make apps seem much smaller than they are.

It controls the screen directly, without a TUI framework. The code comments are in Japanese, written so that you can learn Go as you read.

## Contributing

Bug reports and suggestions are welcome in [Issues](https://github.com/moooda-dev/takibi-cli/issues), in English or Japanese. For code changes:

1. Open an issue
2. Create a branch named `feature/<issue number>-<name>` from `develop`
3. Run the checks below, then open a pull request to `develop`

```sh
go vet ./...
go test ./...
```

If you change the README, please update both [README.md](README.md) and [README.en.md](README.en.md).

## License

[MIT](LICENSE)
