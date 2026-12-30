// SPDX-License-Identifier: MIT
package dialer

import (
	"context"
	"net"
	"syscall"
	"testing"

	"github.com/sagernet/sing-box/adapter"
	C "github.com/sagernet/sing-box/constant"
	M "github.com/sagernet/sing/common/metadata"

	"zte/zx279133sec"
)

type qosOutbound struct {
	adapter.Outbound
	kind string
	mux  bool
}

func (o qosOutbound) Type() string           { return o.kind }
func (o qosOutbound) MultiplexEnabled() bool { return o.mux }

type qosManager struct {
	adapter.OutboundManager
	ob qosOutbound
}

func (m qosManager) Outbound(string) (adapter.Outbound, bool) { return m.ob, true }

func TestTrackConnIPv6QoS(t *testing.T) {
	t.Setenv(zx279133sec.EnvPrismSQMTunnelQoS, "1")
	ctx := adapter.WithContext(context.Background(), &adapter.InboundContext{Outbound: "proxy", Network: "tcp", Destination: M.ParseSocksaddrHostPort("example.org", 6881)})
	for _, tc := range []struct {
		kind string
		mux  bool
		want int
	}{
		{C.TypeVMess, false, zx279133sec.DSCPCS1},
		{C.TypeVMess, true, 0},
		{C.TypeAnyTLS, false, 0},
		{C.TypeDirect, false, 0},
	} {
		c, err := net.DialUDP("udp6", nil, &net.UDPAddr{IP: net.IPv6loopback, Port: 9})
		if err != nil {
			t.Skipf("IPv6 loopback unavailable: %v", err)
		}
		defer c.Close()
		d := DefaultDialer{outboundManager: qosManager{ob: qosOutbound{kind: tc.kind, mux: tc.mux}}}
		_, err = d.trackConn(ctx, M.ParseSocksaddrHostPort("proxy.example", 443), c, nil)
		if err != nil {
			t.Fatal(err)
		}
		raw, err := c.SyscallConn()
		if err != nil {
			t.Fatal(err)
		}
		err = raw.Control(func(fd uintptr) {
			class, e := syscall.GetsockoptInt(int(fd), syscall.IPPROTO_IPV6, syscall.IPV6_TCLASS)
			if e != nil || class>>2 != tc.want {
				t.Errorf("%s mux=%t: DSCP=%d want %d, err=%v", tc.kind, tc.mux, class>>2, tc.want, e)
			}
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}
