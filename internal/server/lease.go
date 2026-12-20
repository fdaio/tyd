package server

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"tyd/internal/audit"
)

// MaxLease bounds one approval lease. A lease is a reusable approval, and an
// unbounded one would be a different mode with a different name.
const MaxLease = time.Hour

type lease struct {
	expires time.Time
	ops     map[string]bool
	// principal is the display name recorded at grant. It is for the lease list
	// and audit records only. Authorization uses the public key in the map key.
	principal string
}

// leaseOps are the requests a lease covers. Create, close, and file operations
// are deliberately absent: they stay single-request decisions.
var leaseOps = map[string]bool{
	opAttach: true,
	opWatch:  true,
	opRead:   true,
	opSend:   true,
}

// leaseKey keys a lease by the principal public key. The name is pairing
// metadata and two principals can share it, so it must not select a lease.
func leaseKey(sessionID, pub string) string {
	return sessionID + "|" + pub
}

// grantLease records a reusable approval for one session and principal public
// key. name is the display name recorded at grant.
func (s *Server) grantLease(sessionID, pub, name string, d time.Duration) {
	if sessionID == "" || pub == "" || d <= 0 {
		return
	}
	if d > MaxLease {
		d = MaxLease
	}
	display := name
	if display == "" {
		display = pub
	}
	s.mu.Lock()
	if s.leases == nil {
		s.leases = make(map[string]lease)
	}
	s.leases[leaseKey(sessionID, pub)] = lease{
		expires:   time.Now().Add(d),
		ops:       leaseOps,
		principal: display,
	}
	s.mu.Unlock()
	s.audit(audit.Event{
		Kind:      audit.KindLeaseGrant,
		SessionID: sessionID,
		Principal: display,
		Reason:    fmt.Sprintf("lease %s", d),
	})
}

// hasLease reports whether this exact principal public key may perform op now.
// An expired lease is removed and audited once.
func (s *Server) hasLease(sessionID, pub, op string) bool {
	if pub == "" {
		return false
	}
	now := time.Now()
	var expired *lease
	s.mu.Lock()
	l, ok := s.leases[leaseKey(sessionID, pub)]
	if ok && now.After(l.expires) {
		delete(s.leases, leaseKey(sessionID, pub))
		expired = &l
		ok = false
	}
	s.mu.Unlock()
	if expired != nil {
		s.audit(audit.Event{
			Kind:      audit.KindLeaseExpire,
			SessionID: sessionID,
			Principal: expired.principal,
			Reason:    "lease expired",
		})
	}
	return ok && l.ops[op]
}

// pendingPrincipal finds the requester a digest names, before decideOnePending
// deletes the record. Empty digest means "the only waiting request"; the
// dispatch path has already refused the ambiguous case. It returns the
// requester public key and display name.
func (s *Server) pendingPrincipal(sessionID, digest string) (pub, name string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, req := range s.pending {
		if req.sessionID != sessionID {
			continue
		}
		if digest != "" && req.digest != digest {
			continue
		}
		return req.principalPub, req.principal
	}
	return "", ""
}

// LeaseInfo is one active lease, for the local list command.
type LeaseInfo struct {
	Principal string    `json:"principal"`
	Expires   time.Time `json:"expires"`
	Ops       []string  `json:"ops"`
}

// leasesFor lists the active leases for one session, dropping anything expired.
func (s *Server) leasesFor(sessionID string) []LeaseInfo {
	now := time.Now()
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []LeaseInfo
	for key, l := range s.leases {
		if !strings.HasPrefix(key, sessionID+"|") {
			continue
		}
		if now.After(l.expires) {
			delete(s.leases, key)
			continue
		}
		ops := make([]string, 0, len(l.ops))
		for op := range l.ops {
			ops = append(ops, op)
		}
		sort.Strings(ops)
		name := l.principal
		if name == "" {
			name = strings.TrimPrefix(key, sessionID+"|")
		}
		out = append(out, LeaseInfo{
			Principal: name,
			Expires:   l.expires,
			Ops:       ops,
		})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Principal != out[j].Principal {
			return out[i].Principal < out[j].Principal
		}
		return out[i].Expires.Before(out[j].Expires)
	})
	return out
}

// revokeLeases removes every lease for a session and reports how many.
func (s *Server) revokeLeases(sessionID string) int {
	s.mu.Lock()
	n := 0
	for key := range s.leases {
		if strings.HasPrefix(key, sessionID+"|") {
			delete(s.leases, key)
			n++
		}
	}
	s.mu.Unlock()
	if n > 0 {
		s.audit(audit.Event{
			Kind:      audit.KindLeaseRevoke,
			SessionID: sessionID,
			Reason:    fmt.Sprintf("%d lease(s) revoked", n),
		})
	}
	return n
}
