package netutil

import (
	"context"
	"net"
	"time"

	"github.com/cockroachdb/errors"
)

// networkPollInterval is the interval between the checks of the network
const networkPollInterval = time.Second

// IsPrivateAddress reports whether address is loopback, link-local, or RFC1918/ULA.
//
// Deprecated: use net.ParseIP(address) with net.IP.IsPrivate, IsLoopback,
// and IsLinkLocalUnicast. IsPrivate does not treat loopback or link-local
// as private; this helper does.
func IsPrivateAddress(address string) (bool, error) {
	ipAddress := net.ParseIP(address)
	if ipAddress == nil {
		return false, errors.New("address is not valid")
	}

	return ipAddress.IsPrivate() || ipAddress.IsLoopback() || ipAddress.IsLinkLocalUnicast(), nil
}

// GetLocalIP returns the non loopback local IP of the host
func GetLocalIP() (string, error) {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return "", errors.WithStack(err)
	}
	for _, address := range addrs {
		// check the address type and if it is not a loopback the display it
		if ipnet, ok := address.(*net.IPNet); ok && !ipnet.IP.IsLoopback() {
			if ipnet.IP.To4() != nil {
				return ipnet.IP.String(), nil
			}
		}
	}
	return "", errors.New("unable to resolve local IP address")
}

// WaitForNetwork will wait until the local IP is available or timeout ocurred.
// To cancel it, use WaitForNetworkContext.
func WaitForNetwork(d time.Duration) (ipaddr string, err error) {
	ctx, cancel := context.WithTimeout(context.Background(), d)
	defer cancel()
	return WaitForNetworkContext(ctx)
}

// WaitForNetworkContext will wait until the local IP is available or ctx is done.
// The IP is checked at least once, even if ctx is already done.
func WaitForNetworkContext(ctx context.Context) (ipaddr string, err error) {
	return waitForIP(ctx, GetLocalIP)
}

func waitForIP(ctx context.Context, getIP func() (string, error)) (string, error) {
	for {
		ip, err := getIP()
		if err == nil {
			return ip, nil
		}
		select {
		case <-ctx.Done():
			return "", errors.Wrapf(ctx.Err(), "network is not available: %s", err.Error())
		case <-time.After(networkPollInterval):
		}
	}
}
