package main

import (
	"encoding/binary"
	"errors"
	"net"
	"strconv"
	"syscall"
	"time"
)

// Read nl80211 station counters for the tethered AP only. The driver's TX
// counts downloads from the client's perspective. No traffic is intercepted.
type Station struct {
	Source   string
	MAC      string
	Down, Up uint64
	Seconds  uint32
	HasBytes bool
}

var le = binary.LittleEndian

func attributes(buf []byte) map[uint16][]byte {
	m := make(map[uint16][]byte)
	for len(buf) >= 4 {
		n := int(le.Uint16(buf))
		if n < 4 || n > len(buf) {
			break
		}
		m[le.Uint16(buf[2:])&0x3fff] = buf[4:n]
		n = (n + 3) &^ 3
		if n > len(buf) {
			break
		}
		buf = buf[n:]
	}
	return m
}
func unpackStation(payload []byte) (Station, bool) {
	a := attributes(payload)
	if len(a[6]) != 6 || len(a[21]) == 0 {
		return Station{}, false
	}
	s := Station{MAC: net.HardwareAddr(a[6]).String()}
	info := attributes(a[21])
	if len(info[16]) == 4 {
		s.Seconds = le.Uint32(info[16])
	}
	if len(info[23]) == 8 && len(info[24]) == 8 {
		s.Up = le.Uint64(info[23])
		s.Down = le.Uint64(info[24])
		s.HasBytes = true
	} else if len(info[2]) == 4 && len(info[3]) == 4 {
		s.Up = uint64(le.Uint32(info[2]))
		s.Down = uint64(le.Uint32(info[3]))
		s.HasBytes = true
	}
	return s, true
}
func netQuery(fd int, family uint16, command byte, attr uint16, value []byte, dump bool) ([][]byte, error) {
	pkt := make([]byte, 24+(len(value)+3)&^3)
	le.PutUint32(pkt, uint32(len(pkt)))
	le.PutUint16(pkt[4:], family)
	flags := uint16(syscall.NLM_F_REQUEST)
	if dump {
		flags |= syscall.NLM_F_DUMP
	}
	le.PutUint16(pkt[6:], flags)
	le.PutUint32(pkt[8:], uint32(command))
	pkt[16] = command
	pkt[17] = 1
	le.PutUint16(pkt[20:], uint16(4+len(value)))
	le.PutUint16(pkt[22:], attr)
	copy(pkt[24:], value)
	if e := syscall.Sendto(fd, pkt, 0, &syscall.SockaddrNetlink{Family: syscall.AF_NETLINK}); e != nil {
		return nil, e
	}
	buf := make([]byte, 65536)
	var records [][]byte
	deadline := time.Now().Add(1200 * time.Millisecond)
	for time.Now().Before(deadline) && len(records) < 128 {
		n, from, e := syscall.Recvfrom(fd, buf, 0)
		if e != nil {
			return nil, e
		}
		src, ok := from.(*syscall.SockaddrNetlink)
		if !ok || src.Pid != 0 {
			continue
		}
		messages, e := syscall.ParseNetlinkMessage(buf[:n])
		if e != nil {
			return nil, e
		}
		for _, msg := range messages {
			if msg.Header.Seq != uint32(command) {
				continue
			}
			if msg.Header.Type == syscall.NLMSG_ERROR || msg.Header.Flags&16 != 0 {
				return nil, errors.New("station unavailable")
			}
			if msg.Header.Type == syscall.NLMSG_DONE {
				if len(msg.Data) >= 4 && le.Uint32(msg.Data) != 0 {
					return nil, errors.New("station incomplete")
				}
				return records, nil
			}
			if msg.Header.Type == family && len(msg.Data) >= 4 {
				records = append(records, append([]byte(nil), msg.Data[4:]...))
				if !dump {
					return records, nil
				}
			}
		}
	}
	return nil, errors.New("station timeout")
}
func stations(ap string) ([]Station, bool) {
	if ap == "" || len(ap) > 15 {
		return nil, false
	}
	idx, e := strconv.Atoi(read("/sys/class/net/" + ap + "/ifindex"))
	if e != nil || idx <= 0 {
		return nil, false
	}
	fd, e := syscall.Socket(syscall.AF_NETLINK, syscall.SOCK_RAW|syscall.SOCK_CLOEXEC, 16)
	if e != nil {
		return nil, false
	}
	defer syscall.Close(fd)
	if syscall.SetsockoptTimeval(fd, syscall.SOL_SOCKET, syscall.SO_RCVTIMEO, &syscall.Timeval{Usec: 500000}) != nil {
		return nil, false
	}
	family, e := netQuery(fd, 16, 3, 2, []byte("nl80211\x00"), false)
	if e != nil || len(family) != 1 {
		return nil, false
	}
	id := attributes(family[0])[1]
	if len(id) != 2 {
		return nil, false
	}
	data, e := netQuery(fd, le.Uint16(id), 17, 3, le.AppendUint32(nil, uint32(idx)), true)
	if e != nil {
		return nil, false
	}
	var out []Station
	for _, b := range data {
		if s, ok := unpackStation(b); ok {
			out = append(out, s)
		}
	}
	return out, true
}
