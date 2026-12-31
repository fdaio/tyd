---
files:
  - "cmd/**/*.go"
  - "internal/**/*.go"
  - "!**/*_test.go"
  - "!internal/safefile/**"
---

# Write state files through safefile

Every file tyd writes in place and later reads back as state (pairing and
peer records, endpoint caches and sequences, output log metadata such as
`output.seq`, `output.epoch`, `output.bound` and `output.clean`, the
update-check cache, keys, certificates and markers that `tyd doctor` reads)
must be written with `safefile.WriteFile` from `internal/safefile`.

A change breaks this requirement when it replaces the content of such a file
with `os.WriteFile`, `os.Create`, or `os.OpenFile` with `O_TRUNC`, or with
a hand-written temp-file-and-rename that skips the `Sync` before the rename.
The first three truncate the destination first, so a full disk, a crash or
a killed daemon leaves the old value gone and the new one empty or partial.
A temp-file-and-rename without `Sync` leaves the destination alone until the
rename, but after a system crash the renamed file can turn out empty or
partial because its data never reached the disk. Either way, tyd restarts
with a reset sequence, a lost pairing or a corrupt cache. #239 and #246 each fixed
files that had been missed.

Not covered: append-only logs opened with `O_APPEND` (daemon log, audit
log, output log segments), lock files, and scratch files in a fresh temporary
directory, such as the upgrade tarball. State files also keep owner-only permissions (`0o600`, inside a
`0o700` directory).

Incorrect:

```go
if err := os.WriteFile(seqPath, []byte(strconv.FormatUint(seq, 10)), 0o600); err != nil {
	return err
}
```

Correct:

```go
if err := safefile.WriteFile(seqPath, []byte(strconv.FormatUint(seq, 10)), 0o600); err != nil {
	return err
}
```
