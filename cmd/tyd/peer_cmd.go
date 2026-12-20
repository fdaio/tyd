package main

import (
	"fmt"
	"io"
	"os"
	"strings"
	"text/tabwriter"
	"time"

	"tyd/internal/client"
	"tyd/internal/cpclient"
	"tyd/internal/peers"
	"tyd/internal/policy"
	"tyd/internal/session"
	"tyd/internal/transport"
)

func runPeer(opts options) error {
	if len(opts.rest) == 0 {
		writePeerHelp(os.Stderr, colorEnabled(os.Stderr))
		return nil
	}
	sub := opts.rest[0]
	args := opts.rest[1:]
	switch sub {
	case "list":
		return runPeerList(opts)
	case "show":
		if len(args) != 1 {
			return fmt.Errorf("usage: tyd peer show <id|alias>")
		}
		return runPeerShow(opts, args[0])
	case "alias":
		return runPeerAlias(opts, args)
	case "role":
		if len(args) != 2 {
			return fmt.Errorf("usage: tyd peer role <id|nick> <list|viewer|operator|admin>")
		}
		return runPeerRole(opts, args[0], args[1])
	case "restore":
		if len(args) != 1 {
			return fmt.Errorf("usage: tyd peer restore <id|nick>")
		}
		return restorePeer(opts, args[0])
	case "help", "-h", "--help":
		writePeerHelp(os.Stderr, colorEnabled(os.Stderr))
		return nil
	default:
		return unknownCommandErr("peer command", sub, peerCommands(), peerUsage())
	}
}

type peerListRow struct {
	ID, Alias, Direction, Paired string
	Archived                     bool
}

func peerListRows(doc *peers.File) []peerListRow {
	// doc.Peers is in write order; List puts the newest pairing on top so this
	// reads like `tyd session list`.
	var rows []peerListRow
	for _, p := range doc.List() {
		rows = append(rows, peerFields(p))
	}
	return rows
}

// peerFields renders one peer for a table. An empty nickname or direction is
// shown as "-" rather than as a blank cell, so a column is never mistaken for a
// missing value.
func peerFields(p peers.Peer) peerListRow {
	nick := p.Nickname
	if nick == "" {
		nick = "-"
	}
	dir := p.Direction
	if dir == "" {
		dir = "-"
	}
	paired := "-"
	if !p.PairedAt.IsZero() {
		paired = p.PairedAt.UTC().Format(time.RFC3339)
	}
	return peerListRow{ID: p.ID, Alias: nick, Direction: dir, Paired: paired}
}

func writePeerList(w io.Writer, rows []peerListRow) {
	tw := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
	fmt.Fprintln(tw, "ID\tALIAS\tDIRECTION\tPAIRED")
	for _, r := range rows {
		dir := r.Direction
		if r.Archived {
			// The marker is on the direction, not a column of its own: an
			// archived peer is still inbound or outbound, and --all must not
			// change the shape of the table.
			dir += " (archived)"
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", r.ID, r.Alias, dir, r.Paired)
	}
	_ = tw.Flush()
}

func runPeerList(opts options) error {
	doc, err := peers.Load(opts.peers)
	if err != nil {
		return err
	}
	pruneArchive(opts)
	arch := loadArchive(opts)
	kept := peerListRows(doc)[:0]
	hidden := 0
	for _, r := range peerListRows(doc) {
		if !arch.PeerArchived(r.ID) {
			kept = append(kept, r)
			continue
		}
		r.Archived = true
		if !opts.all {
			hidden++
			continue
		}
		kept = append(kept, r)
	}
	writePeerList(os.Stdout, kept)
	// An archived peer is hidden, not revoked: it keeps its access and stays
	// dialable. A list that dropped the line without saying so would look like
	// the peer was gone.
	if hidden > 0 {
		fmt.Fprintf(os.Stderr, "\n%d archived peer(s) still trusted; use --all to show them, tyd revoke to remove\n", hidden)
	}
	return nil
}

func runPeerShow(opts options, idOrNick string) error {
	doc, err := peers.Load(opts.peers)
	if err != nil {
		return err
	}
	p, err := doc.Find(idOrNick)
	if err != nil {
		return err
	}

	nick := p.Nickname
	if nick == "" {
		nick = "-"
	}
	dir := p.Direction
	if dir == "" {
		dir = "-"
	}
	paired := "-"
	if !p.PairedAt.IsZero() {
		paired = p.PairedAt.UTC().Format(time.RFC3339)
	}

	writePeerShowFields(os.Stdout, p.ID, nick, dir, paired, shortKey(p.PublicKey), peerRole(opts, p.ID))
	if loadArchive(opts).PeerArchived(p.ID) {
		// A hidden peer that `peer list` does not show still has to be findable,
		// and the line has to say that hiding it changed nothing else.
		fmt.Printf("%-12s %s\n", "archived:", "yes (hidden from peer list; still trusted; tyd peer restore to show)")
	}

	fmt.Println()
	fmt.Println("Endpoint")
	ep, epMeta, epErr := peerEndpointInfo(opts, p.ID)
	if epErr != nil {
		fmt.Printf("  (unavailable: %v)\n", epErr)
	} else {
		addrs := append([]string{ep.Address}, ep.Candidates...)
		fmt.Printf("  address:     %s\n", strings.Join(addrs, ", "))
		transportName := epMeta
		if transportName == "" {
			transportName = string(ep.Kind)
		}
		if transportName == "" {
			transportName = "tls"
		}
		fmt.Printf("  transport:   %s\n", transportName)
		fp := shortFP(ep.CertFP)
		if fp == "" {
			fp = "-"
		}
		fmt.Printf("  fingerprint: %s\n", fp)
	}

	fmt.Println()
	fmt.Println("Reachability")
	if epErr != nil {
		fmt.Println("  unreachable")
	} else if err := client.WaitReady(ep, 2*time.Second); err != nil {
		fmt.Println("  unreachable")
	} else {
		fmt.Println("  reachable")
	}

	alive, closed := 0, 0
	for _, rec := range loadLocalCatalog(opts).List() {
		if rec.PeerID != p.ID {
			continue
		}
		if strings.EqualFold(rec.State, string(session.StateClosed)) {
			closed++
		} else {
			alive++
		}
	}
	fmt.Println()
	fmt.Println("Sessions")
	fmt.Printf("  alive:  %d\n", alive)
	fmt.Printf("  closed: %d\n", closed)
	fmt.Printf("  total:  %d\n", alive+closed)
	return nil
}

func peerEndpointInfo(opts options, peerID string) (client.Endpoint, string, error) {
	platform, err := platformFor(opts)
	if err != nil {
		return client.Endpoint{}, "", err
	}
	cli := cpclient.New(platform)
	raw, err := cli.GetEndpointFull(peerID)
	if err != nil {
		return client.Endpoint{}, "", err
	}
	// Verify the signed record before showing or dialling it. A nil error with
	// an empty Addr means no pinned key exists, which keeps the old display.
	rec, err := verifyEndpointRecord(opts, peerID, raw)
	if err != nil {
		return client.Endpoint{}, "", fmt.Errorf("published endpoint not verified: %w", err)
	}
	if rec.Addr != "" {
		raw.Addr, raw.Candidates, raw.CertFP, raw.Transport = rec.Addr, rec.Candidates, rec.CertFP, rec.Transport
	}
	kind := transport.KindTLS
	transportName := "tls"
	if strings.EqualFold(raw.Transport, "quic") {
		kind = transport.KindQUIC
		transportName = "quic"
	} else if raw.Transport != "" {
		transportName = strings.ToLower(raw.Transport)
	}
	addrs := endpointDialOrder(raw)
	if len(addrs) == 0 {
		return client.Endpoint{}, "", fmt.Errorf("no dial candidates")
	}
	return client.Endpoint{
		Kind:       kind,
		Address:    addrs[0],
		CertFP:     raw.CertFP,
		Candidates: addrs[1:],
	}, transportName, nil
}

func runPeerAlias(opts options, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: tyd peer alias <id|nick> <name> | tyd peer alias rm <id|nick>")
	}
	doc, err := peers.Load(opts.peers)
	if err != nil {
		return err
	}
	if args[0] == "rm" || args[0] == "remove" || args[0] == "unset" {
		if len(args) != 2 {
			return fmt.Errorf("usage: tyd peer alias rm <id|nick>")
		}
		p, err := doc.Find(args[1])
		if err != nil {
			return err
		}
		if err := doc.ClearNickname(p.ID); err != nil {
			return err
		}
		if err := peers.Save(opts.peers, doc); err != nil {
			return err
		}
		fmt.Printf("cleared alias for %s\n", p.ID)
		return nil
	}
	if len(args) != 2 {
		return fmt.Errorf("usage: tyd peer alias <id|nick> <name>")
	}
	p, err := doc.Find(args[0])
	if err != nil {
		return err
	}
	if err := doc.SetNickname(p.ID, args[1]); err != nil {
		return err
	}
	if err := peers.Save(opts.peers, doc); err != nil {
		return err
	}
	fmt.Printf("%s -> %s\n", args[1], p.ID)
	warnDotName("peer alias", args[1], "tyd --peer "+args[1]+" session attach <session_id>")
	return nil
}

func writePeerShowFields(w io.Writer, id, nick, dir, paired, key, role string) {
	fmt.Fprintf(w, "%-12s %s\n", "id:", id)
	fmt.Fprintf(w, "%-12s %s\n", "alias:", nick)
	fmt.Fprintf(w, "%-12s %s\n", "direction:", dir)
	fmt.Fprintf(w, "%-12s %s\n", "paired:", paired)
	fmt.Fprintf(w, "%-12s %s\n", "public key:", key)
	fmt.Fprintf(w, "%-12s %s\n", "role:", role)
}

// peerRole is what policy says, without creating a file just to read it.
func peerRole(opts options, id string) string {
	pol, err := policy.Load(policy.PathFor(opts.peers))
	if err != nil {
		return "-"
	}
	return string(pol.RoleFor(id))
}

func runPeerRole(opts options, idOrNick, roleName string) error {
	doc, err := peers.Load(opts.peers)
	if err != nil {
		return err
	}
	p, err := doc.Find(idOrNick)
	if err != nil {
		return err
	}
	role := policy.Role(strings.ToLower(strings.TrimSpace(roleName)))
	if err := policy.Validate(role); err != nil {
		return err
	}
	ids := make([]string, 0, len(doc.Peers))
	for _, peer := range doc.Peers {
		ids = append(ids, peer.ID)
	}
	path := policy.PathFor(opts.peers)
	pol, err := policy.Ensure(path, ids)
	if err != nil {
		return err
	}
	if err := pol.Set(p.ID, role); err != nil {
		return err
	}
	if err := pol.Save(path); err != nil {
		return err
	}
	fmt.Printf("%s (%s): role %s\n", p.ID, p.Nickname, role)
	return nil
}

func shortKey(key string) string {
	key = strings.TrimSpace(key)
	if key == "" {
		return "-"
	}
	if len(key) > 16 {
		return key[:16] + "…"
	}
	return key
}

func writePeerHelp(w io.Writer, color bool) {
	fmt.Fprintln(w, "Manage paired peers and nicknames.")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Usage:")
	fmt.Fprintln(w, "  tyd peer [command]")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Commands:")
	writeHelpRows(w, []helpRow{
		{"list", "List paired peers (id, alias, direction)"},
		{"show", "Show peer detail, endpoint, reachability"},
		{"alias", "Set a peer nickname (alias)"},
		{"alias rm", "Clear a peer nickname"},
		{"role", "Set a peer's local role: list|viewer|operator|admin"},
		{"restore", "Put an archived peer back in the list"},
	}, color)
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Tips:")
	fmt.Fprintln(w, "  tyd peer alias <id|nick> <name>  Nickname a peer for --peer targeting.")
	fmt.Fprintln(w, "  Use --peer <id|nick> on session dial commands (create/attach/watch/close).")
	fmt.Fprintln(w, "  list --all                 Include peers archived by --archive-ttl.")
	fmt.Fprintln(w, "  Archiving only hides a peer. It keeps its access and stays dialable;")
	fmt.Fprintln(w, "  `tyd revoke <id|nick> --force` is what takes the pairing away.")
}

func peerUsage() string {
	var b strings.Builder
	writePeerHelp(&b, false)
	return b.String()
}
