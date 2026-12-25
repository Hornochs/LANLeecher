#!/usr/bin/env python3
"""Generates exos.snmprec: a simulated Extreme EXOS switch for integration tests.

Run: python3 testdata/snmpsim/gen_exos.py > testdata/snmpsim/exos.snmprec

Modelled on what a real X440-G2 (EXOS 33.4) answers: ifIndex is 1000 * slot +
port, ifName is "1:8" while LLDP calls the port "8", VLANs are interfaces with
ifType 53, and the forwarding table is only in BRIDGE-MIB. The load-sharing
group (ports 5 and 6) follows EXTREME-PORT-MIB. All values are made up; the
community of the agent is its file name (exos).
"""

rows = []


def add(oid, tag, value):
    rows.append((tuple(int(x) for x in oid.split(".")), f"{oid}|{tag}|{value}"))


def interface(idx, name, descr, iftype, up, speed, rin, rout):
    add(f"1.3.6.1.2.1.2.2.1.2.{idx}", "4", descr)
    add(f"1.3.6.1.2.1.2.2.1.3.{idx}", "2", iftype)
    add(f"1.3.6.1.2.1.2.2.1.8.{idx}", "2", 1 if up else 2)
    add(f"1.3.6.1.2.1.31.1.1.1.1.{idx}", "4", name)
    add(f"1.3.6.1.2.1.31.1.1.1.6.{idx}", "70:numeric", f"rate={rin},initial=1000000")
    add(f"1.3.6.1.2.1.31.1.1.1.10.{idx}", "70:numeric", f"rate={rout},initial=1000000")
    add(f"1.3.6.1.2.1.31.1.1.1.15.{idx}", "66", speed)
    add(f"1.3.6.1.2.1.31.1.1.1.18.{idx}", "4", "")


add("1.3.6.1.2.1.1.1.0", "4", "ExtremeXOS (X440G2-8p) version 33.4.1.15 by release-manager")
add("1.3.6.1.2.1.1.2.0", "6", "1.3.6.1.4.1.1916.2.220")
add("1.3.6.1.2.1.1.3.0", "67:numeric", "rate=100,initial=100000")
add("1.3.6.1.2.1.1.5.0", "4", "exos-test")

for port in range(1, 9):
    up = port in (1, 5, 6, 8)
    interface(1000 + port, f"1:{port}", f"X440G2-8p Port {port}", 6, up, 1000 if up else 0, 1000 * port * up, 9000 * port * up)
    add(f"1.3.6.1.2.1.17.1.4.1.2.{port}", "2", 1000 + port)
    add(f"1.0.8802.1.1.2.1.3.7.1.2.{port}", "2", 5)
    add(f"1.0.8802.1.1.2.1.3.7.1.3.{port}", "4", port)
    add(f"1.0.8802.1.1.2.1.3.7.1.4.{port}", "4", "")
interface(1009, "Management", "Management Port", 6, False, 0, 0, 0)
interface(1000004, "Default", "VLAN 00001 (Default)", 53, True, 0, 0, 0)

# forwarding table: (last MAC octet, bridge port); no dot1qTpFdbTable
for last, port in ((0x01, 1), (0x05, 5), (0x08, 8), (0x09, 8)):
    mac = f"2.0.0.0.1.{last}"
    add(f"1.3.6.1.2.1.17.4.3.1.1.{mac}", "4x", f"0200000001{last:02x}")
    add(f"1.3.6.1.2.1.17.4.3.1.2.{mac}", "2", port)
    add(f"1.3.6.1.2.1.17.4.3.1.3.{mac}", "2", 3)

# one LLDP neighbour, a switch on port 8
add("1.0.8802.1.1.2.1.4.1.1.4.0.8.1", "2", 4)
add("1.0.8802.1.1.2.1.4.1.1.5.0.8.1", "4x", "020000000109")
add("1.0.8802.1.1.2.1.4.1.1.7.0.8.1", "4", "Gi1/0/2")
add("1.0.8802.1.1.2.1.4.1.1.8.0.8.1", "4", "")
add("1.0.8802.1.1.2.1.4.1.1.9.0.8.1", "4", "core")
add("1.0.8802.1.1.2.1.4.1.1.12.0.8.1", "4x", "2800")

# load sharing: master 5 with members 5 and 6
for member in (1005, 1006):
    add(f"1.3.6.1.4.1.1916.1.4.3.1.4.1005.{member}", "2", 1)

for _, line in sorted(rows):
    print(line)
