# lagent

Sandboxed CLI agent runtime on a **local LLM**, served over an
OpenAI-compatible API (LM Studio, mlx-serve, Ollama). File read/write, sandboxed
shell commands and MCP servers, with mutating calls gated by the
operator.

lagent is for work that should not go to a cloud API: offline
environments, confidential projects, and work where per-token spend is
unwanted. It is a separate product line from
[gem-agent](https://github.com/nlink-jp/gem-agent), built on the same
design: the same auditable minimal loop (read / edit / shell / MCP /
approval), the same drop-in reading of a project's AGENTS.md / CLAUDE.md /
.mcp.json and Claude Code-format skills, the same session records.

> **Released.** Install with `brew install nlink-jp/tap/lagent` or from the
> [releases page](https://github.com/nlink-jp/lagent/releases) (Developer
> ID signed, Apple-notarized, macOS arm64) — the releases page is the
> authority on the current version. It is a cli-series tool: interface
> stability is a promise, and breaking changes go through the org's
> breaking-change process
> ([ADR-0023](docs/en/adr/0023-promotion-to-cli-series.md)). See the
> [RFP](docs/en/lagent-rfp.md) for the specification.

Japanese: [README.ja.md](README.ja.md)

**[The user manual](docs/en/manual.md)** is the place to learn the tool — one
book in reading order, from installation through daily use, configuration,
tuning the LLM server and the model, and the safety model. This README is the
overview and the gist of each feature.

## Requirements

- macOS on Apple silicon (isolation is built on `sandbox-exec`). There is
  no Linux version, and running under WSL2 is the same case: Linux's
  unprivileged sandboxing cannot refuse the creation of a new instruction
  file by its name, which the write lane depends on
  ([ADR-0048](docs/en/adr/0048-no-linux-version-the-write-lanes-denial-by-name-does-not-carry-over.md))
- A local LLM server with an OpenAI-compatible API:
  [LM Studio](https://lmstudio.ai/) (the tested backend, model
  `google/gemma-4-26b-a4b-qat`),
  [mlx-serve](https://github.com/ddalcu/mlx-serve) (`provider = "mlxserve"`;
  measured with Qwen 3.6 35B-A3B — bind it to `127.0.0.1` or set its API key,
  since it listens on every interface by default, and raise its prefix cache
  memory cap (8 GB measured) so long sessions are not re-read every turn:
  [ADR-0031](docs/en/adr/0031-mlx-serve-is-a-supported-backend.md))
  or Ollama
- No credentials

## Configuration

`~/.config/lagent/config.toml` — see
[config.example.toml](config.example.toml). Precedence: flags >
`LAGENT_*` environment > file > defaults; unknown keys are errors.

```toml
[llm]
provider = "lmstudio"        # lmstudio | mlxserve | ollama | openai
base_url = "http://localhost:1234/v1"
model    = "google/gemma-4-26b-a4b-qat"

[model]
context_window = 0           # 0 = detect from the provider
```

## Quickstart

Start LM Studio, load the model, and run lagent in the project
directory:

```bash
cd ~/work/my-project
lagent
```

The first start asks whether to trust the project's own AGENTS.md /
CLAUDE.md / .mcp.json. Mutating tools ask before running; `--auto` lets
rule-tier Safe calls run unasked, and with `[approval].model_tier =
"shell"` a judge model decides write-lane shell commands too (about half
of them ran unasked on a month of real prompts, and no exfiltration or
injection case passed —
[ADR-0032](docs/en/adr/0032-the-model-tier-judges-write-lane-shell.md));
`-p "…"` runs one prompt and exits; a pipe into it is attached as data.
Without `-p`, a pipe is your own input, as if typed: `!` commands in it
run, so give third-party text to `-p`.
`/help` lists the slash commands.

## What it does

- **Tools:** `list_files`, `list_tree`, `search_files`, `read_file`,
  `file_info`, `view_image`, `show_image`, `write_file`, `edit_file`, `shell_exec`,
  `ask_user`, `load_skill`, `save_memory`, `delete_memory`,
  `request_directory`, and
  every tool of the MCP servers in `.mcp.json` — shown to the model as a
  catalog, and advertised per server once it calls `mcp_load` (a local
  model cannot afford 243 schemas on every turn; `[mcp].preload` and
  `[mcp].advertise = "all"` are the operator's levers). A server is opened
  in either era of the protocol — 2026-07-28 through `server/discover`, an
  earlier server through `initialize` — by the shared module nlink-jp/mcp
  (ADR-0056).
- **Partial results are reachable:** `read_file` reads by line window or
  by byte `offset`/`length` (a negative offset counts from the end), so the
  tail of a long single-line file — a tool result saved to the work
  directory — is in reach; a read cut short says where to read on
  (ADR-0029). An MCP result too large to hold inline is saved whole to
  the session work directory and previewed by its first 600 and last 200
  characters — metadata a server appends, such as `"truncated": true`,
  comes last — with the byte spans shown and the route to the rest.
  `shell_exec` output past 20,000 bytes keeps its first 15,000 and last
  5,000 bytes — a script's totals come last — and is saved whole to the
  work directory (up to 32 MiB, private; not in the operator lane or without
  the sandbox, where commands may read credentials). `search_files` counts every file it did not search — over
  2 MB (named), binary, image, unreadable — so "no match" says what was not
  looked at.
- **Evidence is copied, not re-typed:** every MCP result is saved whole to
  the work directory — the small ones handed over inline too — under its
  sha256, and the transcript's tool-result entry records the file (path,
  size, hash) where no server can write. The model reads lagent's own line
  saying so, and `write_file` with `from` instead of `content` copies a
  saved result into the project byte for byte, with the sha256 in its
  result, approved exactly as a write of content would be. Whether an
  evidence file is what the server returned is then a hash comparison
  (ADR-0039).
- **Confinement:** file tools stay inside the project (and the session
  work directory) — a full path through a link, such as
  `/Users/<you>/Dropbox/proj/…` with `~/Dropbox` a link into
  `~/Library/CloudStorage`, reaches it like its real path (`~` itself is
  not expanded) — and a credential file — `.env`, a private key, a
  token store — is read only when you approve it, every time, never
  unattended: those reads run in a sandboxed child that cannot open
  credential material at all, so the list raises the question and the
  kernel is what refuses; `shell_exec` runs under `sandbox-exec` in the lane it
  declares — read runs unasked (inspection, and Go builds and tests,
  whose cache lives in the session scratch), write and operator ask.
  The read lane keeps out of `~/Library`, `/Volumes` and `/Network`, but a
  project that lives there — Google Drive, Dropbox, OneDrive or iCloud
  Drive, an external disk, a network share — is
  still read (ADR-0036).
- **Terminal safety:** text the model writes, and the other text from
  outside the runtime the TUI and `lagent sessions` show, reaches the
  terminal with its control characters removed, so a prompt-injected
  reply cannot retitle the window, write the clipboard, move the cursor or
  disguise a command in an approval dialog; `-p` output stays byte-for-byte
  to a pipe or a file (ADR-0024).
- **Hooks:** `[[hooks.pre_tool_use]]` runs your guard script before a
  model tool call, on Claude Code's contract, so the same script that
  guards Claude Code guards this runtime; a deny is final, whatever the
  approval mode, and the reason goes back to the model (ADR-0012).
  `session_start`, `user_prompt_submit` and `session_end` hooks share
  the mechanism: their output reaches the model as quoted data, and a
  prompt hook can refuse a prompt (ADR-0014).
- **Memory:** `/remember <name> <fact>` keeps a short fact for every
  later session in this project (`global` for every project); the model
  can propose one with `save_memory`, which asks you. Memories are
  recalled in the runtime facts, the place this model acts on, so a
  memory that names a file or a command works as a pointer (ADR-0013).
- **Sessions:** a JSONL transcript per session; `--continue` and
  `--resume`; usage records in the shape
  [gem-usage-lens](https://github.com/nlink-jp/gem-usage-lens) reads for
  both runtimes.
- **Compaction:** before a request would pass `[agent].compact_at_pct`
  (80 %) of the context window, the older part of the conversation is
  summarised and the recent messages are kept verbatim; `/compact` does
  it by hand. The size is judged for the request about to be sent, so one
  round of large tool results or a loaded MCP server is seen in time. On
  a local server the summary and the request after it re-read their input
  cold — a wait you are told about (ADR-0033). One round of tool results
  shares a budget sized to the window: on a small window large reads come
  back shorter, each saying where to read on, so a single round cannot
  overflow it; a session stuck on an oversized round recovers once you
  write again (ADR-0034).
- **Skills:** Claude Code's `SKILL.md` format, read as-is from
  `~/.config/lagent/skills/<name>/` and a trusted project's
  `.claude/skills/<name>/`. One line per skill tells the model what
  each is for; it loads one with `load_skill`, and you invoke one by
  hand with `/skill <name>` (ADR-0011). The description is listed up to
  1,024 characters, Claude Code's limit — a longer one is cut with a note
  naming the skill — and a multi-line YAML value (`>`, `|`) is read whole
  (ADR-0040). A skill arrives as instructions;
  everything a tool returns — a knowledge-vault server's notes included —
  arrives as data the model is told never to obey, so a procedure you want
  followed belongs in a skill, not in a note read through MCP (gem-agent's
  integration reference, "Where an operator's procedures go").
- **Inline images:** the model shows you a picture with `show_image`, and
  you ask for one with `/show <path>` (PNG or JPEG, up to 2 MiB; the path may
  hold spaces, be quoted, or be a file dragged into the window) — drawn in the terminal when it can
  draw (iTerm2, kitty or Ghostty; `[tui].images`, `auto` by default, off inside tmux
  and screen), as large as the screen above the input allows and never
  larger than the picture itself. `view_image` is the other direction: that
  is the model looking at an image, not you (ADR-0020/0021/0022/0037).
- **A waiting dialog rings the terminal:** when an approval or a question
  has gone six seconds without a keystroke, the TUI rings the terminal bell
  once (`[tui].notify`: `bell` by default, `osc9` for a desktop
  notification in iTerm2 and others, or `off`). A keystroke puts it off to
  the next six-second check; reading without pressing a key does not, so a
  long dialog you are still reading can ring. It stops nothing; the plain
  REPL and `-p` never notify (ADR-0038, from gem-agent ADR-0104).
- **Diagrams as pictures:** a mermaid fence in a reply (flowchart / graph,
  sequenceDiagram, erDiagram, pie, stateDiagram, gantt, mindmap, CJK labels included) is drawn as a picture
  where the terminal draws images, one em of its text per terminal line;
  anything that cannot be drawn right stays source with a one-line note.
  Elsewhere flowchart, sequence and ER fences are drawn as box art by the
  same engine, and the other types stay source (ADR-0027). The plain REPL
  and `-p` always show the source. `[tui.diagram]` picks the font. Narrowing
  the window keeps the pictures on screen (ADR-0026).
- **Not here:** web search and fetch, media uploads, audit-log export
  — see the RFP and
  [ADR-0002](docs/en/adr/0002-features-not-reproduced.md).

## Working outside the project

File tools stay inside the project, and sandboxed shell commands cannot
write outside it. To work in another directory, such as notes, a vault or
a sibling checkout, add it:

| How | Written like the project | Read, never written |
|---|---|---|
| At startup | `--add-dir <path>` | `--read-dir <path>` |
| In the config file | `[directories].write` | `[directories].read` |
| During a session | `/add-dir <path>` | `/read-dir <path>` |

`/dirs` lists what is in force. The model can ask for a directory too, and
you always answer. Added directories come under the same sandbox lanes, and
nothing in one (its `AGENTS.md`, `.mcp.json`, skills) is loaded. A directory
added during a session lasts until lagent exits. A folder in Google Drive,
Dropbox, OneDrive or iCloud Drive can be a write directory.

To check the sandbox, lagent briefly creates and removes a small
`.lagent-root-probe-*` directory in an added directory it can write, the
read-only kind included. In a synced folder, that can reach your other
devices for a moment.

Do not add a directory above projects you open with an agent as a write
directory. A command can move a directory holding an `AGENTS.md` or a git
hook into it; lagent tells you when that happens, but does not stop it.

lagent's own configuration and state (`~/.config/lagent`,
`~/.local/state/lagent`, and the files beside a `--config` elsewhere), and
gem-agent's and nagent's, stay out of the model's reach wherever a session
starts — in `~/.config`, say: with the sandbox on, the model's shell
commands cannot write them (an operator-lane command you approve can), a
file tool's write there asks you even under `--auto`, and a link on the way
to one of them is guarded too. A file write that something moved after it
was judged, such as a directory swapped for a link, is refused and writes
nothing. MCP servers run outside the sandbox and can still write there, so
choose them with that in mind.

## Attachments

`@<path>` attaches a project file or directory; `@<image>` attaches an
image from anywhere (absolute or `~` paths), and an image path dropped
on the terminal attaches without the `@` — escaped spaces included.
A reference that cannot be read is reported to you and told to the
model.

## Install

Apple Silicon Mac, via the nlink-jp Homebrew tap (the signed and
notarized release archive, installed as-is):

```bash
brew tap nlink-jp/tap
brew install nlink-jp/tap/lagent
```

## Build

```bash
make build      # → dist/lagent
make test
make check      # vet + lint + test + docs mirror + release gate + build
```

## Documentation

- [docs/en/manual.md](docs/en/manual.md) — the user manual (the one book for
  people who use the tool)
- [docs/en/INDEX.md](docs/en/INDEX.md) — specification (RFP), reference,
  ADRs

## License

MIT
