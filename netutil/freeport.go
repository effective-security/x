package netutil

import (
	"net"

	"github.com/cockroachdb/errors"
	"github.com/effective-security/xlog"
)

var logger = xlog.NewPackageLogger("github.com/effective-security/x", "netutil")

// FindFreePort returns a free port found on a host.
// Another process can take the port before the caller does: use ReservePort,
// unless only the number of the port can be passed to the one that listens.
func FindFreePort(host string, maxAttempts int) (int, error) {
	var lastErr error
	for range max(1, maxAttempts) {
		l, port, err := ReservePort(host)
		if err != nil {
			lastErr = err
			logger.KV(xlog.ERROR,
				"reason", "unable to reserve port",
				"host", host,
				"err", err.Error())
			continue
		}
		if err := l.Close(); err != nil {
			return 0, errors.Wrapf(err, "unable to release TCP port %d", port)
		}
		return port, nil
	}

	return 0, errors.WithMessage(lastErr, "no free port found")
}

// ReservePort listens on a free port of the host, localhost if it's empty,
// and returns the listener and its port. The caller must close the listener,
// or pass it to a server:
//
//	l, port, err := netutil.ReservePort("localhost")
//	...
//	err = server.Serve(l)
func ReservePort(host string) (net.Listener, int, error) {
	if host == "" {
		host = "localhost"
	}
	addr, err := net.ResolveTCPAddr("tcp", net.JoinHostPort(host, "0"))
	if err != nil {
		return nil, 0, errors.Wrapf(err, "unable to resolve TCP address for host %s", host)
	}
	l, err := net.ListenTCP("tcp", addr)
	if err != nil {
		return nil, 0, errors.Wrapf(err, "unable to listen on %s", addr)
	}
	return l, l.Addr().(*net.TCPAddr).Port, nil
}
