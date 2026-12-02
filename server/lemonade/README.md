# server/lemonade/

Lemonade on the Qwen box (JGA-345, Suite D155): the local-model server that sits behind the router (Suite D98). It runs the box's `llama-server` for you, so a model is loaded, unloaded and listed through one API. The router reaches it as the registry's `qwen` provider; nothing talks to it in front of the router.

Lemonade starts and manages `llama-server` processes on the machine it runs on, and I found nothing in its docs that proxies to a model on another machine. So it runs on the Qwen box, next to the GPU, not on the home server.

| File | What it is |
| --- | --- |
| `config.example.json` | The settings that differ from Lemonade's defaults, for `~/.config/lemonade/config.json` |
| `lemond.conf.example` | The API key file the unit reads, for `~/.config/lemonade/lemond.conf` (mode 0600) |
| `recipe_options.example.json` | The Qwen model's per-model options, for `~/.config/lemonade/recipe_options.json` |

The unit is the one the Arch package ships (`/usr/lib/systemd/user/lemond.service`, a user unit that reads `lemond.conf`), so there is no unit file here.

## What the settings do

| Setting | Why |
| --- | --- |
| `host` | The box's tailnet address, never `0.0.0.0`. Lemonade's control endpoints share the listener. |
| `LEMONADE_API_KEY` | Every request needs `Authorization: Bearer`. The router sends it as the `qwen` provider's key. |
| `cloud_providers: []` | Lemonade can offload to cloud providers; none is configured, so P0 can never leave the box through it. |
| `broadcast: false` | No UDP discovery beacon on the network. |
| `telemetry.enabled: false` | Nothing leaves the box. |
| `max_loaded_models: 1` | The 35B model fills the card's 12 GB, so a second model can't be resident with it. |
| `extra_models_dir` | The GGUF is read in place; no copy and no second download. |
| `llamacpp.vulkan_bin` | The llama.cpp build the box already runs, so Lemonade doesn't download its own. |

The model is keyed `extra.<file name>` in `recipe_options.json` (checked by saving options through `POST /v1/models/<id>/options` on 2026-12-02). `recipe_options.example.json` carries the arguments `llama-qwen.service` used before: 64k context, one slot, `--n-cpu-moe 26`, flash attention on, f16 KV, `-b 2048 -ub 2048`, `--fit off --load-mode none`. Lemonade adds `--jinja --metrics` and manages `-m`, `--port` and `--ctx-size` itself. Lemonade's own launch defaults are larger (`-b 16384 -ub 16384`), so always give the arguments explicitly.

## What was measured (2026-12-01)

Lemonade 2026.47.1, llama.cpp b12494, the same arguments and the same prompt as the plain `llama-server`:

| | Plain `llama-server` | Through Lemonade |
| --- | --- | --- |
| Generation | 21.5 tokens/s | 20.0 and 20.6 tokens/s |
| Load from stopped | about 96 s (from `systemctl start` to healthy; a cold page cache) | about 35 s (a warm page cache) |
| VRAM in use | about 11.8 of 12.9 GB | about 11.7 of 12.9 GB |

The load times aren't comparable, since the page cache differed. The numbers come from loading with explicit arguments through `/api/v1/load`. Saved options (`recipe_options.json`) are merged with Lemonade's per-architecture defaults for this model (`--temp 1.0 --top-p 0.95 --top-k 20 --min-p 0.00`, `preserve_thinking`, `--parallel 1`), which the explicit load didn't add to `llama-server`'s command line. At the cutover, compare `ps` against `llama-qwen.service`'s flags and the sampling defaults before relying on them. The speed difference is about 5% on one 197-token prompt. Streaming, tool calls, `/v1/completions` and model discovery all worked, and a request without the key got a 401.

## The model's name

Lemonade lists a GGUF found in `extra_models_dir` under its file name (`Qwen3.6-35B-A3B-UD-Q4_K_M`), not the old `--alias qwen-35b`. The registry keeps its model ID `qwen-35b` (pools and roles name that), and the overlay sets the model's `name` to Lemonade's. The model ID in Lemonade's `/v1/models` is what `bud doctor --net` compares against.

## Setting it up

1. Install `lemonade-server` from Arch's `extra` repository (`sudo pacman -S lemonade-server`; not `-Sy`).
2. Copy the three example files into `~/.config/lemonade/`, fill in the tailnet address and the llama.cpp path, and put the API key in `lemond.conf` from the 1Password item (`op://vault/Bud Lemonade/password`, mode 0600).
3. Stop `llama-qwen.service` (the card can't hold both), then `systemctl --user enable --now lemond`, and check `GET /v1/models` with the key.
4. In the private overlay's registry, point the `qwen` provider at `http://<box>:13305/v1`, give it `"key": "op://vault/Bud Lemonade/password"` and set the model's `name`. Add `BUD_QWEN_API_KEY=op://vault/Bud Lemonade/password` to the router's env file, then `bud sync` and restart `bud-router`.
5. Disable `llama-qwen.service` once the router answers a P0 request through Lemonade.

Rollback is the reverse: stop and disable `lemond`, start `llama-qwen`, and revert the overlay's registry.

## Open

- `inhibit_suspend` defaults to true in Lemonade, so it holds off the box's own sleep while a model is loaded. The idle-sleep and wake work (JGA-347) has to decide how that interacts with unloading.
- The FIM model (JGA-352) needs a small model that fits beside or instead of Qwen; `max_loaded_models` stays 1 until it is measured.
- Wake-on-LAN is off on the box's main network card.
