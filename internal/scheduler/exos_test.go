package scheduler

import (
	"context"
	"testing"

	"github.com/lan-dot-party/lanleecher/internal/collector"
	"github.com/lan-dot-party/lanleecher/internal/fdb"
	"github.com/lan-dot-party/lanleecher/internal/snmp"
)

// TestEXOSAgainstSimulator reads a simulated Extreme EXOS switch: ports,
// forwarding table, LLDP neighbour and load-sharing group.
func TestEXOSAgainstSimulator(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test")
	}
	target := startSimulator(t)
	target.Creds.Community = "exos"
	ctx := context.Background()
	g, err := snmp.Dial(ctx, target, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer snmp.Close(g)
	snap, err := collector.PollWith(g)
	if err != nil {
		t.Fatal(err)
	}
	names, physical := fdb.IfNames{}, 0
	for idx, i := range snap.Interfaces {
		names[idx] = []string{i.Name, i.Descr}
		if i.Physical() {
			physical++
		}
	}
	if physical != 8 { // neither the management port nor the VLAN
		t.Errorf("%d physical ports, want 8", physical)
	}
	entries, err := fdb.Auto{}.Read(ctx, &session{g: g, target: target})
	if err != nil {
		t.Fatal(err)
	}
	perPort := map[int]int{}
	for _, e := range entries {
		perPort[e.IfIndex]++
	}
	if len(perPort) != 3 || perPort[1001] != 1 || perPort[1005] != 1 || perPort[1008] != 2 {
		t.Errorf("MAC addresses per port: %v", perPort)
	}
	neighbors, err := fdb.LLDPAll(g, names)
	if err != nil {
		t.Fatal(err)
	}
	if n := neighbors[1008]; len(neighbors) != 1 || len(n) != 1 || n[0].SysName != "core" || !n[0].Bridge {
		t.Errorf("neighbors: %+v", neighbors)
	}
	lag, err := fdb.LAGMembers(g, nil)
	if err != nil || len(lag) != 1 || lag[1006] != 1005 {
		t.Errorf("LAG members: %v, %v", lag, err)
	}
}
