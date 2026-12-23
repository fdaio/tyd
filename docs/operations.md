# Operating tyd

## Build from source

```bash
git clone git@github.com:fdaio/tyd.git && cd tyd
make test
make build          # ./tyd
make install        # ~/.local/bin/tyd
make fmt            # gofmt the tree
make controlpanel   # ./controlpanel
make dist           # ./dist/tyd-<os>-<arch>.tar.gz release archives
make dist-relay     # ./dist/tyd-relay-<os>-<arch>.tar.gz relay archives
```

`make install` copies the `tyd` binary to `$(PREFIX)/bin` (`PREFIX` defaults
to `~/.local`) and starts the per-user daemon, which stays up after logout.
Set `DESTDIR` to stage a packaging root without starting a daemon.
`controlpanel` is a separate binary and is not installed.

## Daily release

GitHub Actions workflow `Release` runs every day at 23:00 Asia/Shanghai
(`0 15 * * *` UTC), and can be started by hand. The version is the Shanghai
calendar date plus the 7-character commit id, for example `2026.09.27-19d5e02`.

It publishes one GitHub Release of `main`, marked as a prerelease, when that
commit is not already tagged in this form. The install archives are
`tyd-<os>-<arch>.tar.gz` — one per platform, each holding a single `tyd`, plus
`tyd-relay-<os>-<arch>.tar.gz` for the relay. `install.sh` downloads the one
asset that matches the machine it runs on (about 3.7MB; the per-OS archive it
replaced was 12.4MB and carried the other architecture and the relay as well).
A manual tag such as `v0.1.0` is not a daily version. If `main` has no new commit
since the last daily tag, the workflow succeeds and skips the build and the
release.

Prereleases are not what installs fetch. `install.sh` and `tyd upgrade` read
`/releases/latest`, which GitHub resolves to the newest release that is neither
a draft nor a prerelease. A daily build therefore reaches users only after the
manual `Promote` workflow runs its smoke test and marks it latest. Install a
daily build on purpose by fetching its archive from the release page.

Because the archive name now includes the architecture, an `install.sh` copied
before this change asks for `tyd-<os>.tar.gz` and fails after the next daily
release. Fetch the script again (`curl -fsSL https://raw.githubusercontent.com/fdaio/tyd/main/scripts/install.sh | sh -s -- --platform https://cp.example.com`).

## Run the daemon

```bash
tyd up
```

`tyd serve` is a deprecated alias for `tyd up`.

## Stop the daemon

```bash
tyd down
```

`tyd down` stops the local daemon. Sessions run under their own live agents, so
they keep running; the next `tyd up` adopts them again. When the daemon was
installed as a user service, down stops the service (`systemctl --user stop
tyd.service`, or `launchctl unload` for the LaunchAgent), so launchd's KeepAlive
cannot restart it. Start it again with `tyd up` or the service manager.

`tyd down` is a control command: it is refused inside a tyd session, for the
same reason as `tyd approve`.

By default tyd listens on the Unix socket `~/.tyd/tyd.sock` and **nothing else** —
TLS is opt-in, and the QUIC data plane only starts for a registered daemon.

An unauthenticated connection is closed after 10 seconds, and one daemon accepts
at most 256 concurrent connections. Both bounds apply to the TLS and QUIC
listeners; the Unix socket is local.

```bash
tyd up                                            # unix only (default)
tyd up --listen 127.0.0.1:61211                   # enable TLS
tyd up --socket /tmp/tyd.sock --trust /path/trusted.json
tyd up --tls-cert /path/server.crt --tls-key /path/server.key
tyd up --data-listen off                          # no peer data plane
tyd up --audit-log ~/.tyd/audit.log               # control-event audit trail
tyd up --session-idle-timeout 8h                  # reap unattended sessions
tyd up --session-max-lifetime 24h                 # close sessions older than a day
tyd up --max-sessions-per-peer 8                  # bound one principal's sessions
tyd up --max-sessions-total 32                    # bound the daemon's sessions
tyd up --session-output-log-max 64MB              # per-session output log cap (default)
tyd up --session-send-timeout 5s                   # bound on one send to the PTY (max 30s)
```

## Sandboxed sessions

A session shell can run in a container while the daemon, live agents, keys,
socket, and audit log stay on the host. Pull the image first; the daemon checks
for it and does not pull on its own.

```bash
docker pull debian:bookworm
tyd up --sandbox docker \
  --sandbox-image debian:bookworm \
  --sandbox-workdir "$HOME/work" \
  --sandbox-network none
```

- The workdir is bind-mounted at the same path. A session's `cwd` must stay
  inside it; the container does not see the rest of the host filesystem.
- The root filesystem is read-only, all capabilities are dropped,
  `no-new-privileges` is set, and `/tmp` is a 64MB tmpfs.
- Docker maps the daemon's uid and gid into the container. Rootless podman uses
  `--userns=keep-id`. Add `--sandbox-memory 2g`, `--sandbox-cpus 2`, and
  `--sandbox-pids 512` to bound the session.
- `--sandbox-network none` is the default. Use `bridge` on docker or
  `slirp4netns` on podman when the session needs outbound network. `host` is
  accepted but removes that isolation.
- `--sandbox auto` prefers podman, then docker. `--sandbox-shell` selects the
  shell inside the image; a client cannot override it.
- `tyd doctor` reports the runtime, image, workdir, and whether the image is
  present.
- The daemon inherits its environment, so a non-default Docker context works as
  long as its config is visible to the daemon's `HOME`. Otherwise set
  `DOCKER_HOST` for the daemon.

A container shares the host kernel. It protects the daemon's state and the rest
of the filesystem from the session; it is not a VM and does not make a kernel
escape impossible.

## Data plane and relay

A registered `tyd up` starts a **QUIC** listener on all interfaces (`0.0.0.0:0`)
and publishes its address, candidates, and certificate fingerprint to the Control
Panel (`transport=quic`, ephemeral signaling only, refreshed about every 30 seconds
and expiring after about 90). Clients try candidates in order, then fall back to the
relay.

In `auto` mode the daemon remembers the port it listened on in
`~/.tyd/dataplane.json` and prefers it on the next start, so clients that already
hold an endpoint are not forced back to the Control Panel by a restart. If
another process owns that port, the daemon logs the fallback and listens on an
ephemeral one instead. An explicit `--data-listen HOST:PORT` stays strict and
neither reads nor writes the file. The first Control Panel round runs in the
background, so a slow or unreachable Control Panel does not delay `tyd up`.

A round spends **one** request: `PUT /v1/daemons/{id}/sync` publishes the endpoint
and returns the peer list together, because a daemon needs both on every
interval. The wait is 30 seconds with ±20% jitter, so a fleet started together
does not arrive in one spike, and it backs off 30s → 1m → 2m → 5m on failure,
capped there — a Control Panel that is down is not dialled on a fixed timer
forever, and the relay carries the traffic meanwhile. A successful round resets
it.

A daemon running against a Control Panel older than itself — `install.sh` upgrades
daemons on their own schedule, a self-hosted Control Panel is redeployed by hand
— finds no `/sync` route, says so once on stderr, and keeps using the two-request
path. Redeploying the Control Panel is what halves what the fleet asks of it.

```bash
tyd up --data-listen auto                     # default: 0.0.0.0:0 when registered, off otherwise
tyd up --data-listen 0.0.0.0:61212            # fixed host:port
tyd up --data-listen off                      # no peer data plane
tyd up --advertise example.com                # put this host first in candidates
tyd up --relay off                            # no rendezvous offer or fallback
tyd up --relay http://127.0.0.1:8080/relay    # local Control Panel relay
tyd up --relay https://relay-1.example,https://relay-2.example   # several
```

The relay is a blind WebSocket splice, and the two peers negotiate TLS 1.3
inside it, so what the relay carries is ciphertext. Each side proves its
Ed25519 identity over the TLS exporter, which is also what stops a relay from
re-terminating TLS to impersonate a peer. See
[protocol.md](protocol.md#relay-path-security) for the full boundary, including
the metadata a relay can still observe. While a splice is up, the relay pings
each WebSocket leg every 15s.
Those frames stay out of the terminal byte stream and keep a quiet session from
being cut by proxy idle timeouts (about 100s). The relay is off by default;
point `--relay` at a self-hosted Control Panel's `/relay` or a dedicated
process (`make relay`, `go run ./cmd/relay`, or the compose `relay` service). Phase
status:
[requirements/dataplane-networking.md](requirements/dataplane-networking.md).

### More than one relay

`--relay` takes a comma-separated list. `tyd up` offers on every entry
concurrently and independently, so one unreachable relay does not disturb the
others, and clients walk the same list in order when they fall back.

The relays share no state: an offer lives in the process it registered with, and
a ticket is only ever claimed on that same process. There is no clustering, no
load balancer, and no shared database — which is also why you cannot put several
replicas behind a round-robin proxy. Give each relay its own hostname and list
them all.

An active offer is not displaced. A second connection claiming the same daemon
id is refused while the first is alive, because the id is public and the offer
is unauthenticated. The daemon retries every two seconds, so a legitimate
reconnect takes over as soon as the old connection closes.

```bash
tyd up --relay https://relay-1.example,https://relay-2.example
tyd status | rg relay                                     # shows the list
```

Clients need the same list. A client that only knows one relay can still reach a
server that offers on several; the reverse does not hold.

Note what this does **not** buy: a session already spliced through a relay dies
with that relay process, because its bytes flow through that process. Surviving
*live* sessions is a separate design step, tracked in
[requirements/dataplane-networking.md](requirements/dataplane-networking.md).

A relay does report the address it observed for each side of a call — the
post-NAT source it actually received, rather than a self-reported interface IP.
It is recorded and logged, never dialled: sessions still run over the splice,
unchanged. The client needs `--verbose` to show it:

```
debug1: Relay observed peer at 203.0.113.7:41234 via https://relay-1.example.
```

The server logs the client side on stderr:

```
tyd relay client observed at 198.51.100.9:51234 via https://relay-1.example
```

#### Running a relay fleet

One relay per host, on separate failure domains. Two relays in containers on the
same machine are not redundant — they die together.

Build the binary (each release also ships `tyd-relay-<os>-<arch>.tar.gz`, so a
relay host needs no Go toolchain):

```bash
make relay                              # or: go build -o tyd-relay ./cmd/relay
```

Run it bound to loopback and let a TLS proxy face the internet. The relay serves
plain HTTP and prints a warning to that effect; it also has no authentication at
the WebSocket layer, so do not skip the usual edge hardening.

```ini
# /etc/systemd/system/tyd-relay.service
[Unit]
Description=tyd relay
After=network.target

[Service]
ExecStart=/opt/tyd/tyd-relay -listen 127.0.0.1:9090
Restart=always
User=tyd
NoNewPrivileges=true
ProtectSystem=strict
ProtectHome=true

[Install]
WantedBy=multi-user.target
```

```caddyfile
relay-1.example {
    reverse_proxy 127.0.0.1:9090
}
```

`https://` URLs are upgraded to `wss://` automatically, so the client and the
server need nothing but the list:

```bash
tyd up --relay https://relay-1.example,https://relay-2.example
tyd --relay https://relay-1.example,https://relay-2.example session create --peer laptop
```

`curl -s https://relay-1.example/healthz` returns `ok`. A live server should log
one `relay offering` line per relay.

To run the relay in a container instead, use the compose profile:

```bash
docker compose --profile standalone-relay up -d --build
```

#### If the image build cannot reach the Go module proxy

`go mod download` inside the build talks to `proxy.golang.org`. A host with a
flaky or blocked route to it fails partway through the build like this:

```
18.90 go: github.com/coder/websocket@v1.8.15: Get
  "https://proxy.golang.org/...": net/http: TLS handshake timeout
```

This is a network problem, not a tyd problem. First just retry — a single
handshake timeout is often transient. If it persists, either point the build at
a proxy this host can reach (`GOPROXY` is passed through; unset keeps the
toolchain default):

```bash
GOPROXY=https://your-proxy.example,direct docker compose --profile standalone-relay up -d --build
make docker-source GOPROXY=https://your-proxy.example,direct   # Control Panel
```

or skip the module fetch altogether. `make relay-image` compiles on the host and
packs the result, so nothing is downloaded inside Docker:

```bash
make relay-image   # or: docker build -f Dockerfile.relay.prebuilt -t tyd-relay:local .
```

That is also the fast path on a 1C/1G VPS where an in-Docker compile is slow.

## One-shot deployment

Deploy the Control Panel and dedicated relay on a Docker host with one command:

```bash
curl -fsSL https://raw.githubusercontent.com/fdaio/tyd/main/scripts/deploy.sh \
  | sh -s -- --cp-url https://cp.example.com --relay-url https://relay.example.com
```

It downloads a source archive from GitHub (or stages a checkout with `--source`),
writes `.env` in the deployment directory (mode `0600`), runs
`docker compose --profile standalone-relay up -d --build`, waits for both
`/healthz` endpoints, then prints the `--platform` and `--relay` values for
daemons and clients. Re-running upgrades the stack and keeps the stored URLs and
ports unless flags or environment override them.

| Flag / environment | Default | Purpose |
|---------------------|---------|---------|
| `--cp-url`, `TYD_CP_BASE_URL` | `http://127.0.0.1:8080` | Public Control Panel URL |
| `--relay-url`, `TYD_RELAY_URL` | `http://127.0.0.1:9090` | Public relay URL |
| `--cp-port`, `TYD_CP_PORT` | `8080` | Host port for the Control Panel |
| `--relay-port`, `TYD_RELAY_PORT` | `9090` | Host port for the relay |
| `--dir`, `TYD_DEPLOY_DIR` | `~/.local/share/tyd-selfhost` | Staged source, `.env`, releases |
| `--source`, `TYD_DEPLOY_SOURCE` | download from GitHub | Stage from a local checkout |
| `--ref`, `TYD_DEPLOY_REF` | `main` | GitHub branch, tag, or commit |
| `TYD_DEPLOY_HEALTH_TIMEOUT` | `60` | Seconds to wait for each `/healthz` |

Stop it with the command the script prints (same `docker compose ... down` with
the deployment `.env` and compose file). The containers publish HTTP without TLS;
terminate TLS at the reverse proxy or edge. `GOPROXY` is passed through to the
image build.

## Docker Compose (Control Panel)

Manual alternative to the one-shot script:

```bash
cp .env.example .env      # optional: TYD_CP_BASE_URL / TYD_CP_PORT / TYD_RELAY_PORT
make dist   # tyd-<os>-<arch>.tar.gz; install.sh downloads these from GitHub Releases
docker compose --profile standalone-relay up -d --build
curl -s http://127.0.0.1:8080/healthz
```

Notes:

- The default build compiles **inside** the golang stage, so classic Compose works
  without buildx or a host Go toolchain. With Go on the host, `make docker`
  compiles once and `docker compose up -d` just packs the image.
- `install.sh` is still served at `/install.sh`. The binary is downloaded from
  `https://github.com/fdaio/tyd/releases/latest/download/tyd-<os>-<arch>.tar.gz`.
  Set `TYD_CP_BASE_URL` to this Control Panel's public URL so invite links and
  the served install script name it.
- `--platform` is required on both ends because no hosted Control Panel exists.
- The container listens on `0.0.0.0:8080` with no TLS — terminate at the edge
  (e.g. Cloudflare). Compose caps it at 0.5 CPU and 128 MB. The HTTP server sets
  header, read, write, and idle timeouts, and caps a JSON body at 1 MiB.
- **Control Panel state is in-memory only.** A container restart drops
  registrations, invites, and peer pairs. Every daemon notices on its next round
  (within about 30 seconds), restores its own registration from its local
  `peers.json`, and republishes its endpoint — no restart of `tyd up` needed, and
  a session spliced through the relay at that moment reconnects on the next
  `attach`. The log line is one per event:
  `tyd cp: the Control Panel had forgotten this daemon; restored registration
  <id>`. Trust never depended on the Control Panel: `paired.json` is local, so a
  restore cannot grant access that pairing did not. The relay holds no durable
  session state.
- Optional dedicated relay: `docker compose --profile standalone-relay up -d --build`.

## When the disk fills up

State files under `~/.tyd` are a cache of what the daemon already holds in memory
and what the Control Panel already knows. A failing disk degrades tyd; it does not
stop it.

- **Writes never destroy the previous file.** Every state file is written to a
  temporary file and renamed into place, so a failed write leaves the last good
  version intact.
- **Memory is authoritative.** The daemon reads `peers.json` once at startup. The
  maintenance loop works from memory, retries the write each tick, and says so
  once when the file becomes writable again. Paired peers keep their access while
  the disk is full.
- **`paired.json` is the trust record, and it is local.** `peers.json` is
  rebuilt from the Control Panel on every sync, so a peer listed there is a peer
  the Control Panel asked for. Trust comes from `paired.json` instead, written
  only by pairing and checked against a secret the Control Panel never sees. A
  peer it starts listing gains nothing; a peer it stops listing loses trust. On
  the first run after an upgrade the existing peers are adopted once as `legacy`
  so nobody is cut off — `tyd peer show` marks those, and their trust still
  rests on the Control Panel until they are paired again.
- **Published endpoints are signed, and the signed values are the ones dialled.**
  A daemon signs the address, certificate fingerprint, candidate list, expiry and
  sequence it publishes; a client verifies that signature against the pinned peer
  key before connecting. The Control Panel can carry, withhold or expire a
  record, and can shorten its life, but it cannot alter one, and a client that
  receives a record with no usable signature falls back to the relay rather than
  dialling it. The highest sequence already accepted per peer is kept in
  `paired.json`, so an authentic record older than that is refused across
  restarts.
- **Archiving hides, it never withdraws.** A peer or a closed session that has
  been unused past `--archive-ttl` (default `7d`, env `TYD_ARCHIVE_TTL`) drops out
  of `peer list` and `session list` and is counted in a footer, but it keeps its
  entry in `peers.json`, its record in `paired.json`, and its access. Dialling an
  archived peer works and puts it back; `tyd revoke` is what takes a pairing
  away, and it now needs `--force`. The marks and the peer use clocks live in
  `archive.json`, because both are lost by a `peers.json` rebuild.
- **A damaged `peers.json` is set aside, not trusted.** On startup the file is
  renamed to `peers.json.corrupt.<timestamp>` and the registration and peer list
  are pulled back from the Control Panel using this daemon's identity. The daemon
  id and the pairings survive, and the approval mode is taken from the Control
  Panel rather than reset — recovery never relaxes a `pre` or `post` daemon to
  `full`.
- **Audit write failures warn once** and sessions carry on.
- **Output-log write failures** stop new disk segments and keep the PTY on the
  64KB ring. `tyd doctor` reports `output.err` in the session dir. This is not
  the audit chain; terminal bytes never enter `--audit-log`.

If the Control Panel is also unreachable, the daemon keeps serving local sessions
and tells you to run `tyd doctor --fix` once the disk is healthy.

### "approving all of them would decide requests you were not shown"

More than one request is waiting on a session and `tyd session approve <id>` was
run without saying which. The daemon refuses rather than picking the first, because
approving a session means whatever arrives next is allowed — and the thing that runs
is then not necessarily the thing you were shown.

The error lists each waiting request with its digest. Re-run with the one you meant:

```bash
tyd session approve <id> --digest 98c250848311
```

Identical requests share one waiting record, so a peer retrying does not fill the
list. The number of distinct requests that can wait at once is bounded; past the
limit the request is refused rather than queued, so the entries already waiting stay
readable.

If you are scripting approvals, note that an approving client must send a handshake
version. One built before approvals were bound to a request is refused with an
upgrade message instead of quietly approving everything pending — which is the
behaviour that made this necessary.

An approval can carry a lease: `tyd session approve <id> --lease 15m`. The lease
is reusable until it expires (maximum one hour) and covers attach, watch, read,
and send for that session and principal. It is held in memory, cleared by
`close`, `revoke`, and a daemon restart, and audited as `lease_grant` and
`lease_expire`. Without `--lease`, each request still needs its own approval.
`tyd session lease <id>` lists the active leases and `tyd session lease revoke
<id>` removes them, audited as `lease_revoke`; both run over the local socket.

### A peer that takes a long time to answer

A peer publishes several addresses — a LAN address, a tunnel endpoint, a stale one
from another network — and they are tried **staggered, about 250ms apart**, rather
than one after another. A dead candidate therefore costs a fraction of a second
instead of its whole connect timeout, and the address that answers is the one used.

Candidates are connected and their identity checked in parallel, but **only the
winner logs in.** A login is visible to the target, which can ask for an approval,
rate limit, or count it against a policy, so racing the whole dial would put several
logins in front of one connection.

`connected <address>` in the dial log names the winner. That is usually the whole
diagnosis: a peer behind NAT answers on one address and not the others.

### "sends no handshake version" or "speaks handshake version"

The two ends are not the same build. The handshake carries a protocol version
outside the signature, and each side refuses a version it cannot speak **before**
it verifies anything — which is why this is a clear message instead of the bad
signature an old peer used to produce, indistinguishable from an impostor.

The error names both versions and which side to upgrade. Upgrade that side; there
is no setting to relax it, and no negotiation to fall back on, because a version
that a peer gets to choose is a downgrade attack. A build from before the version
field existed is older than every version there is, so it is refused like any
other incompatible peer.

### "connect: invalid argument" from a live agent

A live agent listens on a unix socket under the live root, and `AF_UNIX`
allows about 104 bytes for the whole path. A long `HOME` overruns it. The
agent then fails to connect with `invalid argument` and no hint, so `tyd up`
and `session create` refuse to start instead, and `tyd doctor` reports
`live socket path` with the length and the limit of 100. Shorten `HOME`, or
move the project to a shorter path. A short fallback socket directory is not
implemented.

### `tyd doctor`

```bash
tyd doctor         # check state files, free space, writability, the live socket path, and output-log write failures
tyd doctor --fix   # set a damaged peers.json aside and rebuild it from the CP
```

`doctor` loads each file the way tyd does, so it reports the real failure rather
than just "file exists". It exits non-zero when something is broken:

```
ok   disk             38.3 GiB free on /home/user/.tyd
ok   writable         /home/user/.tyd
fail peers            /home/user/.tyd/peers.json: empty (truncated by a failed write?)
```

## Status

```bash
tyd status
```

Prints:

1. **Control Panel** — platform URL, relay URL, registration id/url, approval mode,
   published data-plane endpoint (if any)
2. **Peers** — paired peer ids, nicknames, direction, paired-at
3. **Recent** — last peer / session used by this client (`~/.tyd/recent.json`)
4. **Session aliases** — local names from `~/.tyd/aliases.json`
5. **Connections** — live daemon connections (transport, remote, TLS, principal, attached session)

Connections require a reachable daemon and the `list` capability. The Control Panel
and peers sections come from local files (plus an optional endpoint lookup) even if
the daemon is down.

## TLS client

Copy the server's `server.crt` to the client machine, then:

```bash
tyd --addr 127.0.0.1:61211 --tls-cert /path/to/server.crt session create
tyd --addr 127.0.0.1:61211 --tls-cert /path/to/server.crt status
tyd --addr 127.0.0.1:61211 --tls-cert /path/to/server.crt session attach <id>
```

With `--addr`, the client uses TLS and ignores `--socket` for that command. It
**pins** the certificate fingerprint; a different certificate is rejected
(`untrusted server certificate`).

## Trust and permissions

### `trusted.json` shape

```json
{
  "principals": [
    {
      "name": "local",
      "public_key": "<base64 ed25519 public key>",
      "allow": ["list", "create"],
      "sessions": {
        "optional-session-id": ["attach"]
      }
    }
  ]
}
```

| Field | Meaning |
|-------|---------|
| `allow` | Global: only `list`, `create` |
| `sessions` | Optional map of `session_id` → caps |

Session caps: `attach`, `watch`, `read`, `write`, `resize`, `signal`, `close`.
`attach` does not imply `write`; `watch` and `read` do not take the attach slot.
A key that is not listed fails the handshake with `untrusted public key`.

### `policy.json`: the role for each pair

The target assigns every inbound peer a role in `policy.json`, beside
`peers.json`:

```json
{
  "default_role": "list",
  "peers": {
    "<peer-id>": {"role": "operator"}
  }
}
```

| Role | Capabilities |
|------|--------------|
| `list` | `list` only |
| `viewer` | `list`, plus watch and read on any session; no attach, write, resize, signal, or close |
| `operator` | `list` and `create`; owner capabilities on sessions it creates |
| `admin` | viewer and operator |

`tyd peer role <id|nick> <role>` changes the file; `tyd peer show` prints the
current role. The Control Panel cannot grant a role — it can only withhold a
pairing. A downgrade takes effect on the next trust sync and keeps session
grants the peer already holds, so a running session is not torn away.

On the first run after an upgrade, a missing `policy.json` is created with every
currently inbound peer as `operator` and `default_role` as `list`, so existing
pairs keep working and new pairs start minimal. Delete the file to restore the
legacy all-operator behavior.

## Testing trust and TLS locally

```bash
tyd --identity /tmp/tyd-a --trust /tmp/trust-a.json keygen
tyd --socket /tmp/tyd.sock --trust /tmp/trust-a.json --listen off up
# other terminal:
tyd --identity /tmp/tyd-b --trust /tmp/trust-b.json keygen
tyd --socket /tmp/tyd.sock --identity /tmp/tyd-b session create --detach   # expect: untrusted
```

Automated coverage: `go test ./internal/auth ./internal/server ./internal/transport`.

## See also

- [connect.md](connect.md) — pairing and first connection
- [session.md](session.md) — session lifecycle, aliases, approval modes
- [cli.md](cli.md) — full command and flag reference
