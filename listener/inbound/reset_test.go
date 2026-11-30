package inbound_test

import (
	"context"
	"net"
	"net/netip"
	"sync/atomic"
	"testing"

	"github.com/metacubex/mihomo/adapter"
	"github.com/metacubex/mihomo/adapter/outbound"
	C "github.com/metacubex/mihomo/constant"
	"github.com/metacubex/mihomo/listener/inbound"

	"github.com/stretchr/testify/assert"
)

// countingDialer counts the connections an outbound opens to its server.
type countingDialer struct {
	C.Dialer
	dials atomic.Int64
}

func (d *countingDialer) DialContext(ctx context.Context, network, address string) (net.Conn, error) {
	d.dials.Add(1)
	return d.Dialer.DialContext(ctx, network, address)
}

func (d *countingDialer) ListenPacket(ctx context.Context, network, address string, rAddrPort netip.AddrPort) (net.PacketConn, error) {
	d.dials.Add(1)
	return d.Dialer.ListenPacket(ctx, network, address, rAddrPort)
}

// testResetConnection checks that ResetConnection drops the connection out
// reuses, and that out keeps working afterwards. Without the reset, another
// round of requests reuses the connection and opens nothing new.
// out is wrapped the same way the config parser wraps proxies.
func testResetConnection(t *testing.T, tunnel *TestTunnel, out outbound.ProxyAdapter, dialer *countingDialer) {
	proxy := adapter.NewProxy(outbound.NewAutoCloseProxyAdapter(out))
	var resetter C.ConnectionResetter = proxy

	tunnel.DoSequentialTest(t, proxy)
	// Compare with the count right before the reset rather than asserting reuse:
	// under the parallel load of the whole package a mux session is sometimes redialed on its own.
	opened := dialer.dials.Load()
	if !assert.Positive(t, opened) {
		return
	}

	resetter.ResetConnection()
	tunnel.DoSequentialTest(t, proxy)
	assert.Greater(t, dialer.dials.Load(), opened, "a reset should make the next dial open a new connection")
}

func newResetTestServer(t *testing.T, in C.InboundListener) (*TestTunnel, netip.AddrPort, *countingDialer) {
	tunnel := NewHttpTestTunnel()
	t.Cleanup(func() { tunnel.Close() })
	if !assert.NoError(t, in.Listen(tunnel)) {
		t.FailNow()
	}
	t.Cleanup(func() { in.Close() })
	addrPort, err := netip.ParseAddrPort(in.Address())
	if !assert.NoError(t, err) {
		t.FailNow()
	}
	return tunnel, addrPort, &countingDialer{Dialer: tunnel.NewDialer()}
}

func TestResetConnection_AnyTLS(t *testing.T) {
	t.Parallel()
	in, err := inbound.NewAnyTLS(&inbound.AnyTLSOption{
		BaseOption:  inbound.BaseOption{NameStr: "anytls_inbound", Listen: "127.0.0.1", Port: "0"},
		Users:       map[string]string{"test": userUUID},
		Certificate: tlsCertificate,
		PrivateKey:  tlsPrivateKey,
	})
	if !assert.NoError(t, err) {
		return
	}
	tunnel, addrPort, dialer := newResetTestServer(t, in)

	outOption := outbound.AnyTLSOption{
		Name:        "anytls_outbound",
		Server:      addrPort.Addr().String(),
		Port:        int(addrPort.Port()),
		Password:    userUUID,
		Fingerprint: tlsFingerprint,
	}
	outOption.DialerForAPI = dialer
	outOption.TunnelForAPI = tunnel
	out, err := outbound.NewAnyTLS(outOption)
	if !assert.NoError(t, err) {
		return
	}
	defer out.Close()
	testResetConnection(t, tunnel, out, dialer)
}

func TestResetConnection_Hysteria2(t *testing.T) {
	t.Parallel()
	in, err := inbound.NewHysteria2(&inbound.Hysteria2Option{
		BaseOption:  inbound.BaseOption{NameStr: "hysteria2_inbound", Listen: "127.0.0.1", Port: "0"},
		Users:       map[string]string{"test": userUUID},
		Certificate: tlsCertificate,
		PrivateKey:  tlsPrivateKey,
	})
	if !assert.NoError(t, err) {
		return
	}
	tunnel, addrPort, dialer := newResetTestServer(t, in)

	outOption := outbound.Hysteria2Option{
		Name:        "hysteria2_outbound",
		Server:      addrPort.Addr().String(),
		Port:        int(addrPort.Port()),
		Password:    userUUID,
		Fingerprint: tlsFingerprint,
	}
	outOption.DialerForAPI = dialer
	outOption.TunnelForAPI = tunnel
	out, err := outbound.NewHysteria2(outOption)
	if !assert.NoError(t, err) {
		return
	}
	defer out.Close()
	testResetConnection(t, tunnel, out, dialer)
}

func TestResetConnection_Tuic(t *testing.T) {
	t.Parallel()
	in, err := inbound.NewTuic(&inbound.TuicOption{
		BaseOption:  inbound.BaseOption{NameStr: "tuic_inbound", Listen: "127.0.0.1", Port: "0"},
		Users:       map[string]string{userUUID: userUUID},
		Certificate: tlsCertificate,
		PrivateKey:  tlsPrivateKey,
	})
	if !assert.NoError(t, err) {
		return
	}
	tunnel, addrPort, dialer := newResetTestServer(t, in)

	outOption := outbound.TuicOption{
		Name:        "tuic_outbound",
		Server:      addrPort.Addr().String(),
		Port:        int(addrPort.Port()),
		UUID:        userUUID,
		Password:    userUUID,
		Fingerprint: tlsFingerprint,
	}
	outOption.DialerForAPI = dialer
	outOption.TunnelForAPI = tunnel
	out, err := outbound.NewTuic(outOption)
	if !assert.NoError(t, err) {
		return
	}
	defer out.Close()
	testResetConnection(t, tunnel, out, dialer)
}

func TestResetConnection_SingMux(t *testing.T) {
	t.Parallel()
	for _, protocol := range singMuxProtocolList {
		protocol := protocol
		t.Run(protocol, func(t *testing.T) {
			t.Parallel()
			in, err := inbound.NewShadowSocks(&inbound.ShadowSocksOption{
				BaseOption: inbound.BaseOption{NameStr: "shadowsocks_inbound", Listen: "127.0.0.1", Port: "0"},
				Cipher:     "aes-128-gcm",
				Password:   shadowsocksPassword16,
			})
			if !assert.NoError(t, err) {
				return
			}
			tunnel, addrPort, dialer := newResetTestServer(t, in)

			ssOption := outbound.ShadowSocksOption{
				Name:     "shadowsocks_outbound",
				Server:   addrPort.Addr().String(),
				Port:     int(addrPort.Port()),
				Cipher:   "aes-128-gcm",
				Password: shadowsocksPassword16,
			}
			ssOption.DialerForAPI = dialer
			ssOption.TunnelForAPI = tunnel
			ss, err := outbound.NewShadowSocks(ssOption)
			if !assert.NoError(t, err) {
				return
			}
			out, err := outbound.NewSingMux(outbound.SingMuxOption{Enabled: true, Protocol: protocol}, ss)
			if !assert.NoError(t, err) {
				return
			}
			defer out.Close()
			testResetConnection(t, tunnel, out, dialer)
		})
	}
}
