# CLI reference

`tyd --help`, `tyd session help`, and `tyd peer help` are authoritative and track
the binary. This page is the map plus the defaults.

## Commands

| Group | Command | Role |
|-------|---------|------|
| Sessions | `session create` | Create a session and attach (`--detach` prints the id only) |
| | `session list` | List local sessions (alive first, newest first; PEER shows the peer's nickname when it has one) |
| | `session attach` | Attach interactively (exclusive); id, alias, or recent |
| | `<session>.<peer>` | Attach shortcut: `tyd jammy.laptop` is `tyd --peer laptop session attach jammy` |
| | `session watch` | Follow output read-only; id, alias, or recent |
| | `session read` | Pull output by cursor: `--cursor`, `--epoch`, `--wait`, `--until-match`, `--until-idle`, `--max-bytes`, `--json`, `--follow`. Live-agent sessions only |
| | `session send` | Type into a session nobody is attached to; refuses while a human holds the keyboard. `--stdin` reads raw bytes, `--json` reports the cursor |
| | `session approve` | Approve a PENDING session, or one waiting request on it (local unix only); `--lease D` also grants a reusable approval for attach/watch/read/send |
| | `session lease` | List or revoke leases: `session lease <id>`, `session lease revoke <id>` (local unix only) |
| | `session reject` | Reject a PENDING session (local unix only) |
| | `session close` | Close a session (kept as history) |
| | `session rm` | Forget a **closed** session in the local catalog (`--force`); its aliases go with it |
| | `session restore` | Put an archived session back in `session list` |
| | `session alias` | Name a session: `<name>`, `<session_id> <name>`, `set`, `list`, `rm` |
| Peers | `peer list` | List paired peers (id, alias, direction), newest pairing first; archived peers are hidden unless `--all` |
| | `peer show <id\|alias>` | Show peer detail, endpoint, reachability, and whether the pairing record verifies |
| | `peer alias <id\|nick> <name>` | Set a peer nickname (`peer alias rm <id\|nick>` clears it) |
| | `peer role <id\|nick> <role>` | Set the peer's local role: `list`, `viewer`, `operator`, or `admin` |
| | `peer restore` | Put an archived peer back in `peer list` |
| | `revoke` | Revoke a paired peer (either side), with `--force` |
| Pairing | `keygen` | Generate the Ed25519 identity (also created automatically) |
| | `register` | Register with the Control Panel (`--force` replaces) |
| | `invite` | Mint an invite, print the accept line, wait (10m TTL); `invite revoke <token>` |
| | `accept` | Accept an invite (token or a pasted accept line), `--as <nickname>`. Already paired: print that peer instead of failing. If the peer has a live endpoint, print `tyd session create --peer <nick\|id>` |
| Daemon | `up` | Start the daemon (unix socket; TLS off by default) |
| | `down` | Stop the local daemon; live sessions keep running |
| | `status` | Show CP registration, peers, aliases, connections |
| | `approval` | Show or set the approval mode: `full`, `pre`, `post` |
| | `doctor` | Check state files and disk; `--fix` rebuilds `peers.json` |
| | `audit` | Verify the audit log's hash chain (default `~/.tyd/audit.log`; `--audit-log PATH`) |
| | `version` | Print the build version (`tyd dev` for a source build) |
| | `upgrade` | Download and install the newest promoted release; refuses when no checksum is published |
| | `serve` | Deprecated alias for `up` |

Removed forms: `tyd create`, `tyd list`, and friends are rejected with a hint to
use `tyd session …`. The top-level `tyd alias` still works but prints a
deprecation note — prefer `tyd session alias`.

## Self-upgrade

`tyd version` prints the tag the binary was built with, or `tyd dev` for a
source build.

`tyd upgrade` installs the newest **promoted** release. Daily builds off `main`
are prereleases, so it does not see them; see
[operations.md](operations.md#daily-release). It:

- downloads the archive that matches this platform, and refuses to install when
  the release publishes no SHA-256 for it;
- runs the extracted binary with `version` and checks that it reports the
  expected tag;
- swaps the binary atomically, and restores the previous one if the swap fails;
- refuses when the binary lives under a package manager prefix (Homebrew),
  because the manager owns the file.

The daemon is not restarted: it keeps serving the old binary until `tyd up` runs
again. After other commands on a terminal, tyd prints a one-line notice when a
newer release exists. The check is cached for 24 hours, silent on failure,
skipped when `CI` is set, and disabled by `TYD_NO_UPDATE_CHECK=1`. A source
build does not check.

## Sandboxed sessions

`tyd up --sandbox docker|podman` runs each session shell in a container. The
daemon, live agents, keys, socket, and audit log stay on the host; the container
sees only the bind-mounted workdir.

- `--sandbox-image` is required and must already be local. The daemon does not
  pull it.
- `--sandbox-workdir` is required. It is mounted at the same path inside the
  container, and a client's `cwd` must stay inside it.
- `--sandbox-network` is `none` by default. Docker also accepts `bridge`, and
  podman accepts `slirp4netns`, when the session needs outbound network.
- `--sandbox-shell` is `/bin/sh` by default. In this mode a client cannot choose
  a different shell.
- The container runs read-only, with all capabilities dropped,
  `no-new-privileges`, a 64MB `tmpfs` at `/tmp`, and the daemon's uid (docker)
  or `--userns=keep-id` (podman).
- `--sandbox auto` prefers podman, then docker. `tyd doctor` checks the runtime,
  the image, and the workdir.

This is not a VM: the container shares the host kernel. Use a VM or a separate
user when a kernel escape is in scope. The workdir is writable, and everything
in it is visible to the session.

## Scripted use

`session create --json` prints one object and does not attach:

```json
{"id":"7f3a...","state":"DETACHED","peer":"build"}
```

`session list --json` returns `{"sessions":[...]}` plus `hidden` when archived
rows are omitted. `session close --json` returns `{"id":"...","state":"CLOSED"}`.
`session send --json` and `session read --json` return the cursor and one page
per line. Errors stay on stderr with a non-zero exit code.

A scripted loop:

```bash
SID=$(tyd --peer build session create --json | jq -r .id)
tyd --peer build session send "$SID" --stdin --json <<'EOF'
make test
EOF
tyd --peer build session read "$SID" --json --wait 60s --until-match 'PASS|FAIL'
tyd --peer build session close "$SID" --json
```

## Flags

Accepted as `--flag value` or `--flag=value`, before or after the command.

### Connection

| Flag | Meaning | Default |
|------|---------|---------|
| `--socket PATH` | Unix socket (alias `-socket`) | `~/.tyd/tyd.sock` |
| `--listen ADDR\|off` | Manual TLS listen for `up` | `off` |
| `--data-listen MODE` | QUIC data plane: `auto`, `off`, `HOST:PORT` (`auto` = all interfaces when registered, off otherwise) | `auto` |
| `--advertise HOST` | Host to prefer in published candidates | interface IPs |
| `--addr HOST:PORT` | TLS client endpoint (overrides `--socket` for that command) | — |
| `--peer ID\|NICK` | Target a paired peer for session dial commands | recent, else single outbound; otherwise an error |
| `--relay URL[,URL…]\|off` | Dual-NAT rendezvous; offer on and fall back to each in turn (self-hosted) | `off` |
| `--tls-cert PATH` | Server certificate / client pin | `~/.tyd/server.crt` |
| `--tls-key PATH` | Server key | `~/.tyd/server.key` |

### Paths and identity

| Flag | Meaning | Default |
|------|---------|---------|
| `--identity PATH` | Client identity | `~/.tyd/id_ed25519` |
| `--trust PATH` | Trust file | `~/.tyd/trusted.json` |
| `--peers PATH` | Paired peers file | `~/.tyd/peers.json` |
| `--aliases PATH` | Session aliases file | `~/.tyd/aliases.json` |
| `--recent PATH` | Recent peer/session file | `~/.tyd/recent.json` |
| `--archive PATH` | Archive marks and use clocks | `~/.tyd/archive.json` |
| `--platform URL` | Self-hosted Control Panel URL | none (required to register or accept) |

### Behavior

| Flag | Meaning |
|------|---------|
| `--approval MODE` | Approval mode at register time: `full`, `pre`, `post` (default `full`) |
| `--audit-log PATH` | `up`: record control events as JSON lines (e.g. `~/.tyd/audit.log`) |
| `--session-idle-timeout D` | `up`: close sessions idle this long, e.g. `8h` (default off) |
| `--session-max-lifetime D` | `up`: close sessions older than this, e.g. `24h` (default off) |
| `--max-sessions-per-peer N` | `up`: sessions one principal may hold (default `0` = unlimited; `8` for an agent host) |
| `--max-sessions-total N` | `up`: sessions the daemon may hold (default `0` = unlimited; `32` for an agent host) |
| `--session-output-log-max SIZE` | `up`: per-session output log cap, e.g. `64MB` (default 64MB) |
| `--session-send-timeout DURATION` | `up`: how long one send may wait for the PTY, max `30s` (default `5s`) |
| `--sandbox MODE` | `up`: session runtime: `host`, `auto`, `docker`, or `podman` (default `host`) |
| `--sandbox-image IMAGE` | `up`: container image; must already be local |
| `--sandbox-workdir DIR` | `up`: host directory bind-mounted at the same path |
| `--sandbox-network MODE` | `up`: `none` (default), `bridge` (docker), `slirp4netns` (podman), or `host` |
| `--sandbox-memory SIZE` | `up`: container memory limit, e.g. `2g` |
| `--sandbox-cpus N` | `up`: container CPU limit, e.g. `2` |
| `--sandbox-pids N` | `up`: container PID limit |
| `--sandbox-shell PATH` | `up`: shell inside the image (default `/bin/sh`) |
| `--archive-ttl D` | Hide a peer, or a closed session, unused this long: `7d`, `168h`, `off` (default `7d`; env `TYD_ARCHIVE_TTL`) |
| `--as NAME` | Peer nickname when accepting an invite |
| `--no-wait` | `register` / `invite`: print the accept line and exit |
| `--shell PATH` | `session create`: shell to run; must be listed in the **daemon's** `/etc/shells` (default: the daemon's own shell) |
| `--detach` | `session create`: print the id only |
| `--lease D` | `session approve`: also grant a reusable approval for this session and principal, capped at `1h`; covers attach, watch, read, and send |
| `--json` | `session create` / `list` / `close`: print one JSON object; `create` implies `--detach` |
| `--all` | `peer list` / `session list`: include archived rows |
| `--verbose` | `session create/attach/watch`: SSH-style connect debug on stderr; also reports a prune that could not write |
| `--force` | `register`: replace an existing registration (invalidates peers); `revoke` / `session rm`: delete without asking |
| `--fix` | `doctor`: rebuild a damaged `peers.json` from the Control Panel |
| `--live PATH` | `up` / `doctor`: live-agent state root (default `~/.tyd/live`) |

## State directory

Everything lives under `~/.tyd`:

| Path | Contents |
|------|----------|
| `tyd.sock` | Unix socket (CLI ↔ daemon) |
| `id_ed25519`, `id_ed25519.pub` | Identity (private key mode `0600`) |
| `trusted.json` | Bootstrap trust: public keys and capabilities |
| `peers.json` | Paired peers; a cache of what the daemon already holds |
| `policy.json` | Local role for each peer, beside `peers.json`; never read from the Control Panel |
| `aliases.json` | Client-local session names |
| `recent.json` | Last peer / session used by this client |
| `endpoint-cache.json` | Peer endpoints that passed signature verification against `paired.json`; tried before the Control Panel (`0600`) |
| `dataplane.json` | Last data-plane port this daemon listened on, reused on restart when free (`0600`) |
| `sessions.json` | Client-local session catalog read by `session list` |
| `archive.json` | Which peers and sessions are archived, and when each peer was last dialled. Kept out of `peers.json` on purpose: that file is rebuilt from the Control Panel on every sync, and `doctor --fix` replaces it outright |
| `live/<id>/` | Per-session live-agent socket, metadata, PID, and sequenced output segments (`output.<seq>`, `0600`; deleted on close) |
| `audit.log` | Only when `--audit-log` points here |
| `tyd.log`, `tyd.pid` | Written by the `nohup` install fallback |

## Peer and session targeting

`--peer` applies to the commands that dial a daemon: `session create`, `attach`,
`watch`, and `close`. Without it, tyd uses `recent.json` when present, else the
only outbound peer, else falls back to the local unix socket; with several
outbound peers it errors and asks for `--peer`. `session list` ignores `--peer`
and never dials.

`tyd <session>.<peer>` is the attach shortcut. The left side is a session alias
or id; the right side is a peer nickname or id. `tyd jammy.laptop` is the same
command as `tyd --peer laptop session attach jammy`. The token must contain
exactly one `.`, both sides must be non-empty, and no extra arguments are
accepted. A `--peer` flag that names a different peer is an error. Names that
themselves contain `.` stay on the long form — `tyd session alias` and
`tyd peer alias` accept such a name and warn that the shortcut cannot use it.
This shortcut only attaches; it does not watch or close.
