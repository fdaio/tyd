---
files:
  - "cmd/**/*.go"
  - "internal/**/*.go"
  - "!**/*_test.go"
---

# Bound every read of untrusted input

Data that tyd does not control must be read with a size limit that is checked
before memory grows to match it. Untrusted input includes frames and
handshakes from peers and relays (most of them unauthenticated when the read
starts), HTTP request and response bodies on both sides of the Control Panel,
release metadata and `checksums.txt` fetched during an upgrade, and stdin
or flag values passed to the CLI that the daemon would reject later anyway.

A change breaks this requirement when it:

- reads such a source with `io.ReadAll`, `json.NewDecoder(...).Decode` or
  `bufio.Scanner` without an `io.LimitReader`, `http.MaxBytesReader` or a
  length check first;
- allocates a buffer from a length the peer declares (`make([]byte, n)`)
  before the bytes arrive, as `ReadFrame` did before #249;
- turns a read past the limit into a silent partial read instead of an error.
  Read `limit+1` bytes and reject a longer result;
- converts a signed size or count to an unsigned type without rejecting
  negative values, as `--max-bytes` did before #243.

Without a bound, a hostile peer, Control Panel or mirror can make the daemon
or CLI allocate without limit with a few bytes of header. #193, #241, #243
and #249 each fixed one of these.

Incorrect:

```go
data, err := io.ReadAll(resp.Body)
```

Correct:

```go
body, err := io.ReadAll(io.LimitReader(res.Body, maxResponseBody+1))
if err != nil {
	return nil, err
}
if len(body) > maxResponseBody {
	return nil, fmt.Errorf("cp response exceeds %d bytes", maxResponseBody)
}
```
