// Package flake implements a distributed unique ID generator inspired by Twitter's Snowflake.
//
// A Flake ID is composed of (LSB → MSB)
//
//	16 bits for a machine id
//	 6 bits for a sequence number
//	41 bits for time in units of 1 msec from StartTime
package flake

import (
	"hash/fnv"
	"math/rand/v2"
	"net"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/effective-security/xlog"
)

var logger = xlog.NewPackageLogger("github.com/effective-security/x", "flake")

// IDGenerator defines an interface to generate unique ID accross the cluster
type IDGenerator interface {
	// NextID generates a next unique ID.
	NextID() uint64
}

// DefaultIDGenerator for the app. It must not be replaced after it's used:
// to have another one, use NewIDGenerator and pass it as IDGenerator.
var DefaultIDGenerator IDGenerator

// NowFunc returns the current time; it's overridden in tests.
var NowFunc = time.Now

func init() {
	DefaultIDGenerator = NewIDGenerator(Settings{
		StartTime: DefaultStartTime,
	})
}

// These constants are the bit lengths of Flake ID parts.
const (
	BitLenMachineID = 16                                    // bit length of machine id, 2^16
	BitLenSequence  = 6                                     // bit length of sequence number
	BitLenTime      = 63 - BitLenMachineID - BitLenSequence // bit length of time
	MaskSequence16  = uint16(1<<BitLenSequence - 1)
	MaskSequence    = uint64(MaskSequence16) << BitLenMachineID
	MaskMachineID   = uint64(1<<BitLenMachineID - 1)

	FlakeTimeUnit = int64(1 * time.Millisecond)
)

// DefaultStartTime provides default start time for the Flake
var DefaultStartTime = time.Date(2021, 1, 1, 0, 0, 0, 0, time.UTC).UTC()

// Settings configures Flake:
//
// StartTime is the time since which the Flake time is defined as the elapsed time.
// If StartTime is 0, the start time of the Flake is set to "2021-01-01 00:00:00 +0000 UTC".
// If StartTime is ahead of the current time, Flake is not created.
//
// MachineID returns the unique ID of the Flake instance.
// If MachineID returns an error, Flake is not created.
// If MachineID is nil, default MachineID is used.
// Default MachineID returns the lower 16 bits of the first non-loopback
// interface address. If there is none, it's a hash of the host name, or a random
// number. In tests (testing.Testing()), it is FNV-32 of os.Args[0].
//
// CheckMachineID validates the uniqueness of the machine ID.
// If CheckMachineID returns false, Flake is not created.
// If CheckMachineID is nil, no validation is done.
type Settings struct {
	StartTime      time.Time
	MachineID      func() (uint16, error)
	CheckMachineID func(uint16) bool
}

// Flake is a distributed unique ID generator.
type Flake struct {
	mutex       sync.Mutex
	startTime   int64
	elapsedTime int64
	sequence    uint16
	maxSequence uint16
	machineID   uint16
	firstID     uint64
	lastID      uint64
}

// NewIDGenerator returns a new Flake configured with the given Settings.
// NewIDGenerator panics in the following cases:
// - Settings.StartTime is ahead of the current time.
// - Settings.MachineID returns an error.
// - Settings.CheckMachineID returns false.
func NewIDGenerator(st Settings) IDGenerator {
	sf := new(Flake)
	sf.sequence = MaskSequence16

	now := NowFunc()
	if st.StartTime.IsZero() {
		st.StartTime = DefaultStartTime
	}

	if st.StartTime.After(now) {
		logger.Panicf("start time %s is ahead of current time: %s",
			st.StartTime.Format(time.RFC3339), now.Format(time.RFC3339))
	}
	sf.startTime = toFlakeTime(st.StartTime)

	var err error
	if st.MachineID == nil {
		sf.machineID = defaultMachineID()
	} else {
		sf.machineID, err = st.MachineID()
	}
	if err != nil {
		logger.Panicf("machine ID failed: %+v", err)
	}
	if st.CheckMachineID != nil && !st.CheckMachineID(sf.machineID) {
		logger.Panicf("CheckMachineID ID failed: %d", sf.machineID)
	}

	sf.firstID = sf.NextID()
	idTime := IDTime(sf, sf.firstID)

	logger.KV(xlog.DEBUG,
		"start_time", st.StartTime.Format(time.RFC3339),
		"start_flaketime", sf.startTime,
		"machine_id", sf.machineID,
		"first_id", sf.firstID,
		"frist_id_meta", Decompose(sf.firstID),
		"first_id_time", idTime.Format(time.RFC3339),
	)

	return sf
}

// NextID generates a next unique ID.
// After the Flake time overflows, NextID panics.
func (sf *Flake) NextID() uint64 {
	sf.mutex.Lock()
	defer sf.mutex.Unlock()

	current := currentElapsedTime(sf.startTime)
	if sf.elapsedTime < current {
		sf.elapsedTime = current
		sf.sequence = 0
	} else { // sf.elapsedTime >= current
		sf.sequence = (sf.sequence + 1) & MaskSequence16
		if sf.sequence > sf.maxSequence {
			sf.maxSequence = sf.sequence
		}

		if sf.sequence == 0 {
			sf.elapsedTime++
			overtime := sf.elapsedTime - current
			sleep := sleepTime((overtime))
			//logger.Noticef("sleep_overtime=%v", sleep)
			time.Sleep(sleep)
		}
	}

	sf.lastID = sf.toID()
	return sf.lastID
}

func toFlakeTime(t time.Time) int64 {
	return t.UnixNano() / FlakeTimeUnit
}

func fromFlakeTime(f int64) time.Time {
	return time.Unix(0, f*FlakeTimeUnit).UTC()
}

func currentElapsedTime(startTime int64) int64 {
	return toFlakeTime(NowFunc()) - startTime
}

func sleepTime(overtime int64) time.Duration {
	return time.Nanosecond *
		time.Duration(overtime*FlakeTimeUnit-NowFunc().UnixNano()%FlakeTimeUnit)
}

func (sf *Flake) toID() uint64 {
	if sf.elapsedTime >= 1<<BitLenTime {
		logger.Panic("over the time limit")
	}

	return uint64(sf.elapsedTime)<<(BitLenSequence+BitLenMachineID) |
		uint64(sf.sequence)<<BitLenMachineID |
		uint64(sf.machineID)
}

func machineIDFromProgram() uint16 {
	h := fnv.New32a()
	h.Write([]byte(os.Args[0]))
	return uint16(h.Sum32())
}

// IsTestRun reports whether the current process is a `go test` binary.
func IsTestRun() bool {
	return testing.Testing()
}

// NOTE: we don't fail here, as Mac and test containers may not have InterfaceAddrs
func defaultMachineID() uint16 {
	if IsTestRun() {
		id := machineIDFromProgram()
		logger.KV(xlog.DEBUG, "reason", "test_mode", "program", os.Args[0], "id", id)
		return id
	}

	as, err := net.InterfaceAddrs()
	if err != nil {
		logger.KV(xlog.ERROR, "reason", "InterfaceAddrs", "err", err)
	}
	if id, ok := machineIDFromAddrs(as); ok {
		return id
	}

	id := machineIDFromHost(os.Hostname())
	logger.KV(xlog.WARNING, "reason", "no_private_ip", "id", id)
	return id
}

// machineIDFromHost returns ID from the host name, or a random one.
// It's not 0, so that hosts without the network do not have the same ID.
func machineIDFromHost(hostname string, err error) uint16 {
	if err == nil && hostname != "" {
		h := fnv.New32a()
		h.Write([]byte(hostname))
		if id := uint16(h.Sum32()); id != 0 {
			return id
		}
	}
	return 1 + rand.N(uint16(MaskMachineID))
}

// machineIDFromAddrs returns the lower 16 bits of the first non-loopback address
func machineIDFromAddrs(as []net.Addr) (uint16, bool) {
	for _, a := range as {
		ipnet, ok := a.(*net.IPNet)
		if !ok || ipnet.IP.IsLoopback() {
			continue
		}
		ip := ipnet.IP.To16()
		last := len(ip)
		id := (uint16(ip[last-2])<<8 + uint16(ip[last-1])) & uint16(MaskMachineID)
		//logger.Noticef("machine_id=%d, ip=%v, ip_len=%d", id, ip.String(), last)
		return id, true
	}
	return 0, false
}

// Decompose returns a set of Flake ID parts.
func Decompose(id uint64) map[string]uint64 {
	msb := id >> 63
	time := id >> (BitLenSequence + BitLenMachineID)
	sequence := (id & MaskSequence) >> BitLenMachineID
	machineID := id & MaskMachineID
	return map[string]uint64{
		"id":         id,
		"msb":        msb,
		"time":       time,
		"sequence":   sequence,
		"machine_id": machineID,
	}
}

// IDTime returns the timestamp of the flake ID.
func IDTime(g IDGenerator, id uint64) time.Time {
	start := int64(0)
	if fl, ok := g.(*Flake); ok {
		start = fl.startTime
	}
	return fromFlakeTime(start + int64(id>>(BitLenSequence+BitLenMachineID)))
}

// FirstID returns the first ID generated by the generator.
func FirstID(g IDGenerator) uint64 {
	if fl, ok := g.(*Flake); ok {
		return fl.firstID
	}
	return 0
}

// LastID returns the last ID generated by the generator.
func LastID(g IDGenerator) uint64 {
	if fl, ok := g.(*Flake); ok {
		return fl.lastID
	}
	return 0
}
