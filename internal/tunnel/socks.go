package tunnel

import (
	"errors"
	"io"
	"net"
	"strconv"
	"time"

	"golang.org/x/crypto/ssh"
)

// The part of SOCKS5 (RFC 1928) a browser or curl needs: no authentication, CONNECT, and all three kinds
// of addresses. Names are not looked up here but passed on, so they mean what they mean on the server.

const (
	socksVersion = 5
	socksTimeout = 10 * time.Second // for the whole handshake

	socksNoAuth       = 0x00
	socksNoMethod     = 0xff
	socksConnect      = 0x01
	socksIPv4         = 0x01
	socksName         = 0x03
	socksIPv6         = 0x04
	socksOK           = 0x00
	socksNotAllowed   = 0x02
	socksUnreachable  = 0x04
	socksRefused      = 0x05
	socksBadCommand   = 0x07
	socksBadAddrKind  = 0x08
	maxPort           = 65535
	socksReplyPadding = 6 // address 0.0.0.0 and port 0: the client has no use for them
)

var errSocks = errors.New("not a SOCKS5 request")

// socksRequest reads a request. reply must be called once with the outcome of connecting to addr.
func socksRequest(c net.Conn) (addr string, reply func(error) error, err error) {
	_ = c.SetDeadline(time.Now().Add(socksTimeout))
	head := make([]byte, 2)
	if _, err := io.ReadFull(c, head); err != nil {
		return "", nil, err
	}
	if head[0] != socksVersion {
		return "", nil, errSocks // SOCKS4, or somebody speaks HTTP to the port
	}
	methods := make([]byte, head[1])
	if _, err := io.ReadFull(c, methods); err != nil {
		return "", nil, err
	}
	method := byte(socksNoMethod)
	for _, m := range methods {
		if m == socksNoAuth {
			method = socksNoAuth
		}
	}
	if _, err := c.Write([]byte{socksVersion, method}); err != nil {
		return "", nil, err
	}
	if method == socksNoMethod {
		return "", nil, errSocks
	}

	answer := func(code byte) error {
		msg := append([]byte{socksVersion, code, 0, socksIPv4}, make([]byte, socksReplyPadding)...)
		_, err := c.Write(msg)
		return err
	}
	req := make([]byte, 4)
	if _, err := io.ReadFull(c, req); err != nil {
		return "", nil, err
	}
	if req[0] != socksVersion {
		return "", nil, errSocks
	}
	size := 0
	switch req[3] {
	case socksIPv4:
		size = net.IPv4len
	case socksIPv6:
		size = net.IPv6len
	case socksName:
		n := make([]byte, 1)
		if _, err := io.ReadFull(c, n); err != nil {
			return "", nil, err
		}
		size = int(n[0])
	}
	if size == 0 {
		_ = answer(socksBadAddrKind)
		return "", nil, errSocks
	}
	rest := make([]byte, size+2)
	if _, err := io.ReadFull(c, rest); err != nil {
		return "", nil, err
	}
	if req[1] != socksConnect {
		_ = answer(socksBadCommand)
		return "", nil, errSocks
	}
	host := string(rest[:size])
	if req[3] != socksName {
		host = net.IP(rest[:size]).String()
	}
	port := int(rest[size])<<8 | int(rest[size+1])
	return net.JoinHostPort(host, strconv.Itoa(port)), func(dialErr error) error {
		err := answer(socksCode(dialErr))
		// The handshake is over: from here on the connection may be silent for as long as it likes.
		_ = c.SetDeadline(time.Time{})
		return err
	}, nil
}

func socksCode(err error) byte {
	if err == nil {
		return socksOK
	}
	var oe *ssh.OpenChannelError
	if errors.As(err, &oe) {
		switch oe.Reason {
		case ssh.Prohibited:
			return socksNotAllowed
		case ssh.ConnectionFailed:
			return socksRefused
		}
	}
	return socksUnreachable
}
