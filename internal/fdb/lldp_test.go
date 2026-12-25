package fdb

import (
	"testing"

	"github.com/gosnmp/gosnmp"

	"github.com/lan-dot-party/lanleecher/internal/snmp"
)

func TestChassisString(t *testing.T) {
	pdu := func(v any) gosnmp.SnmpPDU { return gosnmp.SnmpPDU{Type: gosnmp.OctetString, Value: v} }
	for _, c := range []struct {
		sub  int
		in   gosnmp.SnmpPDU
		want string
	}{
		{4, pdu([]byte{0x02, 0, 0, 0, 0, 0x0a}), "02:00:00:00:00:0a"},
		{7, pdu([]byte{0x02, 0, 0, 0, 0, 0x0b}), "02:00:00:00:00:0b"}, // six binary bytes are a MAC whatever the subtype
		{4, pdu([]byte("02-00-00-00-00-0C")), "02:00:00:00:00:0c"},    // MAC as text
		{4, pdu([]byte("0:1:2:3:4:5")), "00:01:02:03:04:05"},          // single-digit octets
		{7, pdu([]byte("core-1\x00")), "core-1"},                      // locally assigned text
		{5, pdu([]byte{0xc0, 0xa8, 0, 1, 7}), "c0:a8:00:01:07"},       // binary, not a MAC
	} {
		if got := chassisString(c.sub, c.in); got != c.want {
			t.Errorf("chassisString(%d, %v) = %q, want %q", c.sub, c.in.Value, got, c.want)
		}
	}
}

func TestNamesAndPreferred(t *testing.T) {
	ns := []Neighbor{{SysName: "ap"}, {SysName: ""}, {SysName: "core", Bridge: true}, {SysName: "ap"}}
	if got := Names(ns); got != "ap, ?, core" {
		t.Errorf("Names = %q", got)
	}
	if n, ok := Preferred(ns); !ok || n.SysName != "core" {
		t.Errorf("Preferred = %+v %v", n, ok)
	}
	if n, _ := Preferred(ns[:2]); n.SysName != "ap" {
		t.Errorf("Preferred without bridge = %+v", n)
	}
	if _, ok := Preferred(nil); ok {
		t.Error("Preferred(nil) ok")
	}
}

func TestPortFinder(t *testing.T) {
	exos := IfNames{1001: {"1:1", "Model Port 1"}, 1048: {"1:48", "Model Port 48"}, 2048: {"2:48", "Model Port 48"}, 1053: {"Management", ""}}
	plain := IfNames{8: {"port8", "x"}, 9: {"x", "port8"}, 3: {"x", ""}, 48: {"48", ""}, 60: {"1:48", ""}}
	for _, c := range []struct {
		names IfNames
		port  string
		want  int // 0 = not found
	}{
		{exos, "48", 1048}, // standalone EXOS
		{exos, " 1:1 ", 1001},
		{exos, "2:48", 2048},
		{exos, "management", 1053},
		{exos, "7", 0},
		{exos, "", 0},
		{plain, "48", 48},   // the exact name wins
		{plain, "Port8", 8}, // ifName before ifDescr
		{plain, "x", 3},     // then the lowest ifIndex
	} {
		if got, ok := portFinder(c.names)(c.port); got != c.want || ok != (c.want != 0) {
			t.Errorf("%q: got %d %v, want %d", c.port, got, ok, c.want)
		}
	}
}

func TestLoadshareMembers(t *testing.T) {
	got := loadshareMembers([]snmp.Row{intRow(1, 1047, 1047), intRow(1, 1047, 1048), intRow(2, 1001, 1002), intRow(1, 5)})
	if len(got) != 1 || got[1048] != 1047 {
		t.Errorf("got %v", got)
	}
}
