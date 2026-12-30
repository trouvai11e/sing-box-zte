// SPDX-License-Identifier: MIT
package zxsec

import (
	"crypto/tls"
	"io"
	"net"
	"testing"

	N "github.com/sagernet/sing/common/network"
)

type rawWrapper struct {
	*net.TCPConn
	read, write, pending bool
}

func (w rawWrapper) Upstream() any               { return w.TCPConn }
func (w rawWrapper) ReaderReplaceable() bool     { return w.read }
func (w rawWrapper) WriterReplaceable() bool     { return w.write }
func (w rawWrapper) NeedHandshakeForRead() bool  { return w.pending }
func (w rawWrapper) NeedHandshakeForWrite() bool { return w.pending }

type countedWrapper struct{ rawWrapper }

func (w countedWrapper) UnwrapReader() (io.Reader, []N.CountFunc) { return w.TCPConn, nil }
func (w countedWrapper) UnwrapWriter() (io.Writer, []N.CountFunc) { return w.TCPConn, nil }

func TestExtractRawConn(t *testing.T) {
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	c, err := net.Dial("tcp4", l.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	tcp := c.(*net.TCPConn)
	for _, tc := range []struct {
		v           any
		read, write bool
	}{
		{tcp, true, true},
		{tls.Client(c, &tls.Config{}), false, false},
		{rawWrapper{tcp, true, false, false}, true, false},
		{rawWrapper{tcp, false, true, false}, false, true},
		{rawWrapper{tcp, true, true, true}, false, false},
		{countedWrapper{rawWrapper{tcp, true, true, false}}, false, false},
	} {
		if (extractRawConn(tc.v, false) != nil) != tc.read || (extractRawConn(tc.v, true) != nil) != tc.write {
			t.Errorf("unexpected raw access for %#v", tc.v)
		}
	}
}
