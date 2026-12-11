package flake

import (
	"net"
	"testing"

	"github.com/cockroachdb/errors"
	"github.com/stretchr/testify/assert"
)

func TestMachineIDFromAddrs(t *testing.T) {
	t.Parallel()
	ipNet := func(ip string) net.Addr {
		return &net.IPNet{IP: net.ParseIP(ip)}
	}

	tcases := []struct {
		name  string
		addrs []net.Addr
		id    uint16
		found bool
	}{
		{name: "none"},
		{name: "loopback", addrs: []net.Addr{ipNet("127.0.0.1")}},
		{name: "not IPNet", addrs: []net.Addr{&net.TCPAddr{IP: net.ParseIP("10.0.1.2")}}},
		{
			name:  "first",
			addrs: []net.Addr{ipNet("127.0.0.1"), ipNet("10.0.1.2"), ipNet("10.0.3.4")},
			id:    0x0102,
			found: true,
		},
		// it's a valid ID
		{name: "zero", addrs: []net.Addr{ipNet("10.1.0.0")}, found: true},
	}
	for _, tc := range tcases {
		t.Run(tc.name, func(t *testing.T) {
			id, found := machineIDFromAddrs(tc.addrs)
			assert.Equal(t, tc.found, found)
			assert.Equal(t, tc.id, id)
		})
	}
}

func TestMachineIDFromHost(t *testing.T) {
	t.Parallel()
	id := machineIDFromHost("host1", nil)
	assert.NotZero(t, id)
	assert.Equal(t, id, machineIDFromHost("host1", nil))
	assert.NotEqual(t, id, machineIDFromHost("host2", nil))

	// random, and never 0
	for range 1000 {
		assert.NotZero(t, machineIDFromHost("", nil))
		assert.NotZero(t, machineIDFromHost("host1", errors.New("no host")))
	}
}
