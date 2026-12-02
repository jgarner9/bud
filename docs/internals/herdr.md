# Herdr

How Bud works with Herdr, the agent workspace on the desktop and the phone (JGA-292, JGA-354; Suite D156 to D158). Herdr replaced the Tauri client on 2026-11-19. What is checked and what is still to prove on real hardware are kept apart below, because most of the proof needs Jason's Mac, his phone or the home server.

## What Herdr is

Facts read from Herdr's own repositories and site on 2026-12-02. The projects are weeks old (both repositories were created 2026-10-16) and herdr-core was at v0.1.22, so expect change.

| Piece | What it does | Notes |
| --- | --- | --- |
| herdr-core (`hc`) | Runs programs in terminals that outlive any window, on one machine, and serves an API over a Unix socket. Draws nothing. | Linux and macOS. Installs to `~/.local/bin/herdr-core` with `hc` beside it. On Linux the core and its terminals run as systemd user services, so logging out of SSH doesn't end them (it tries to enable lingering). |
| Herdr app | The desktop window on top of hc: spaces of tabs and panes, a sidebar of agents sorted by what they need, panels drawn by small JavaScript mods. | macOS (Apple Silicon), Windows and Linux (needs a desktop session and Vulkan). Its files are plain text in `~/.config/herdr-app`. It updates itself in the background and takes over when quit and reopened; terminals keep running. Usage telemetry is on by default (Settings → Privacy). |
| Herdr mobile | Reaches herdr-core on each machine over SSH. No Herdr account or server in between. Tailscale SSH works without a key. | Works with herdr-core only. **Herdr TUI, the older terminal product, isn't supported**, and agents started there don't show up. |
| Herdr TUI | The original terminal multiplexer, with its own server. | Not used by Bud. |

An agent's status (working, blocked, done, idle) comes only from what the program reports through OSC 7501, the Program Status Protocol. Herdr doesn't scrape the screen or recognise agents; a program that reports nothing is a plain terminal.

Herdr's API trusts the whole account: any process running as the same user can create terminals, type into them and read them. SSH is the only login layer, and herdr-core adds none. Mods are trusted JavaScript with the user's access.

## What Bud does (Suite D156)

Bud checks Herdr and never installs, updates or configures it.

- **`herdr` profile component** (it replaces the unbuilt `app`). `bud install --device <name>` and `bud doctor` look for herdr-core on every device that lists it, and for the Herdr app on a device that also runs `ide`, where the window opens.
- **Version floor.** An older herdr-core than 0.1.22 (the version this integration was checked against) is a warning, never a failure, since Herdr updates itself and an older core still runs.
- **Install commands are Herdr's own.** A missing part is named with Herdr's one-line installer, which the user runs. Bud doesn't pipe a remote script into a shell.
- **No layout, mod, keys file or wrapper from Bud.** A shipped layout would track an API that changes weekly, and a mod is trusted code. Bud IDE opens in a Herdr terminal like any program: `bud`, or `bud agent` for OpenCode's own TUI.

Why Bud doesn't own the updates: Herdr's updater is its own (background download, takeover on restart, core updates with `hc update`), and the core's updates are checked against a SHA-256 from Herdr's own release server rather than a separate signing key. Bud's signed, no-downgrade channels (D60) can't wrap that. Herdr is also not on the approval path (D97): it moves keystrokes and shows screens, so pinning it would buy little.

Not decided here and left open: whether `bud install` should offer to run Herdr's installer after a yes, as it does for the OpenCode npm package.

## Approvals (Suite D157)

Herdr is not an approval channel. JGA-354 keeps Signal approvals until another surface is proven equivalent, and nothing here proves that.

- An approval inside a Herdr terminal is the runtime's own native prompt, shown where Jason is present (D99). The unattended rules stand: an ask nobody answers is refused.
- Herdr's API makes one point sharper. A process running as Jason can type into another terminal with `hc keys` or `hc send`, so an agent with a shell could answer the native OpenCode prompt in a sibling terminal. Native prompts were never a boundary under D97, which enforces approvals at Bud-owned leaves only, and that still holds. `hc send` refuses a program that reports `blocked` unless forced, which is a guard against accident and not a boundary.
- JGA-354's "Done when" list (push notifications, Signal fallback at five minutes, one record resolved by either channel) is Tauri-era text. It is narrowed to the architecture update's wording: the phone is an interface to terminals, and Signal stays the approval channel.

## Status reports (Suite D158)

Bud sends no OSC 7501 of its own.

- **OpenCode 2.3.2 (the pin) reports its own status** from its TUI: idle at start, working during a turn, blocked for a permission or question. This is a third-party report on herdr-core 0.1.21, macOS (opencode issue 65596); it still needs confirming on Bud's machines.
- **Hermes v0.23.2 (the pin) doesn't.** Hermes added OSC 7501 to its classic CLI and `--tui` on 2026-11-22 (PR 140837), after v0.23.2 (2026-11-16) and v0.23.3 (2026-11-19). The first release that carries it hasn't been checked. Until the pin moves, a Hermes terminal shows on the phone as a plain terminal with no state. Moving the pin is its own task: the bud-signal plugin requires `==0.23.2`, and the approval probes (D97) must run again.
- **Open upstream question.** An issue reports that on OpenCode 2.3.2 `hc send` pastes text but its Enter doesn't submit; OpenCode's maintainers couldn't reproduce it in a plain PTY. Herdr mobile's compose box sends a paste then Enter, so the phone test below covers it.

## To prove on real hardware

None of this can run in the cloud session that wrote this note. Each line is a check with a pass condition; the step list for Jason is item 39 in `revisit.md`.

| Check | Where | Passes when |
| --- | --- | --- |
| Install and `bud doctor` | Mac, home server | `herdr-core 0.1.22` or newer shows OK; the app shows on the Mac; telemetry decision made |
| IDE in a Herdr terminal | Mac | `bud` opens Neovim in a pane; Bud's leader keys and `<A-…>` maps work; none is taken by Herdr's `keys.json` (it binds `ctrl-shift-…` and `alt-1…` globally) |
| OpenCode status | Mac | `hc ls` shows `opencode` with `idle`, `working` and `blocked` changing across a turn that asks for a permission |
| Quit and update | Mac | quitting the app or updating it leaves the Neovim and OpenCode terminals running and reattachable |
| Bud update | Mac | `bud update` while Neovim is open in a pane doesn't disturb it |
| herdr-core on the home server | home server | `hc` starts as a user service and survives an SSH logout (lingering on) |
| Phone sign-in | phone | the open question in item 39 is settled, then the phone lists the home server's terminals |
| Phone terminals | phone | a kept terminal running the planning OpenCode and one running `hermes` open, take typing and a compose paste, and keep their state after backgrounding the app |
| Hermes state | phone | known to show no state at the pin; recorded, not failed |

## Not built

Herdr desktop workspace layout (`bud` opening a prepared space), mobile approvals, and any Herdr-side push. Each waits on the checks above.
