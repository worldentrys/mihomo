package outbound

import (
	"errors"

	C "github.com/metacubex/mihomo/constant"
)

// Adapters that keep connections shared between dials implement
// C.ConnectionResetter, so a caller can drop them after a network change.
// Adapters that dial a new connection per request have nothing to reset.

var errNetworkChanged = errors.New("network changed")

var (
	_ C.ConnectionResetter = (*autoCloseProxyAdapter)(nil)
	_ C.ConnectionResetter = (*SingMux)(nil)
	_ C.ConnectionResetter = (*AnyTLS)(nil)
	_ C.ConnectionResetter = (*Hysteria)(nil)
	_ C.ConnectionResetter = (*Hysteria2)(nil)
	_ C.ConnectionResetter = (*ShadowQuic)(nil)
	_ C.ConnectionResetter = (*Snell)(nil)
	_ C.ConnectionResetter = (*Ssh)(nil)
	_ C.ConnectionResetter = (*Sudoku)(nil)
	_ C.ConnectionResetter = (*Trojan)(nil)
	_ C.ConnectionResetter = (*TrustTunnel)(nil)
	_ C.ConnectionResetter = (*Tuic)(nil)
	_ C.ConnectionResetter = (*Vless)(nil)
	_ C.ConnectionResetter = (*Vmess)(nil)
)

func resetConnection(adapter C.ProxyAdapter) {
	if r, ok := adapter.(C.ConnectionResetter); ok {
		r.ResetConnection()
	}
}

// ResetConnection implements C.ConnectionResetter
func (p *autoCloseProxyAdapter) ResetConnection() {
	resetConnection(p.ProxyAdapter)
}

// ResetConnection implements C.ConnectionResetter
func (s *SingMux) ResetConnection() {
	s.client.Reset()
	resetConnection(s.ProxyAdapter)
}

// ResetConnection implements C.ConnectionResetter
func (t *AnyTLS) ResetConnection() {
	t.client.ResetConnection()
}

// ResetConnection implements C.ConnectionResetter
func (h *Hysteria) ResetConnection() {
	if h.client != nil {
		h.client.ResetConnection()
	}
}

// ResetConnection implements C.ConnectionResetter
func (h *Hysteria2) ResetConnection() {
	if h.client != nil {
		// Unlike Close, this leaves the client usable: the next dial opens a new connection.
		_ = h.client.CloseWithError(errNetworkChanged)
	}
}

// ResetConnection implements C.ConnectionResetter
func (s *ShadowQuic) ResetConnection() {
	s.client.ResetConnection()
}

// ResetConnection implements C.ConnectionResetter
func (s *Snell) ResetConnection() {
	if s.pool != nil {
		s.pool.ResetConnection()
	}
}

// ResetConnection implements C.ConnectionResetter
func (s *Ssh) ResetConnection() {
	s.cMutex.Lock()
	client := s.client
	s.client = nil
	s.cMutex.Unlock()
	if client != nil {
		_ = client.Close()
	}
}

// ResetConnection implements C.ConnectionResetter
func (s *Sudoku) ResetConnection() {
	s.muxDialer.ResetConnection()
}

// ResetConnection implements C.ConnectionResetter
func (t *Trojan) ResetConnection() {
	if t.gunClient != nil {
		t.gunClient.ResetConnection()
	}
}

// ResetConnection implements C.ConnectionResetter
func (t *TrustTunnel) ResetConnection() {
	t.client.ResetConnection()
}

// ResetConnection implements C.ConnectionResetter
func (t *Tuic) ResetConnection() {
	t.client.ResetConnection()
}

// ResetConnection implements C.ConnectionResetter
func (v *Vless) ResetConnection() {
	if v.gunClient != nil {
		v.gunClient.ResetConnection()
	}
	if v.xhttpClient != nil {
		v.xhttpClient.ResetConnection()
	}
}

// ResetConnection implements C.ConnectionResetter
func (v *Vmess) ResetConnection() {
	if v.gunClient != nil {
		v.gunClient.ResetConnection()
	}
	if v.mekyaClient != nil {
		v.mekyaClient.ResetConnection()
	}
}
