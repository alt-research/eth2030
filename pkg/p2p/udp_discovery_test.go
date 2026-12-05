package p2p

import (
	"fmt"
	"net"
	"path/filepath"
	"sync"
	"testing"
	"time"

	gethcrypto "github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/p2p/enode"
)

func discoveryFixture(t *testing.T, v4, v5 bool) *udpDiscovery {
	t.Helper()
	key, err := gethcrypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	d, err := listenUDPDiscovery(Config{DiscoveryV4: v4, DiscoveryV5: v5}, key, &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(d.close)
	return d
}

func TestUDPDiscoveryAuthenticatedV5AndWrongIdentity(t *testing.T) {
	a, b := discoveryFixture(t, false, true), discoveryFixture(t, false, true)
	if _, err := a.v5.Ping(b.local.Node()); err != nil {
		t.Fatal("authenticated WHOAREYOU/session/PING", err)
	}
	encoded := b.local.Node().String()
	decoded, err := enode.Parse(enode.ValidSchemes, encoded)
	if err != nil || decoded.ID() != b.local.ID() || decoded.UDP() != b.conn.LocalAddr().(*net.UDPAddr).Port {
		t.Fatal("signed ENR or UDP endpoint", err)
	}
	wrong, _ := gethcrypto.GenerateKey()
	forged := enode.NewV4(&wrong.PublicKey, b.local.Node().IP(), 0, b.local.Node().UDP())
	if _, err := a.v5.Ping(forged); err == nil {
		t.Fatal("UDP endpoint accepted with another node's identity")
	}
}

func TestUDPDiscoveryV4V5ShareSocketAndClose(t *testing.T) {
	a, b := discoveryFixture(t, true, true), discoveryFixture(t, true, true)
	if _, err := a.v4.Ping(b.local.Node()); err != nil {
		t.Fatal("v4", err)
	}
	if _, err := a.v5.Ping(b.local.Node()); err != nil {
		t.Fatal("v5", err)
	}
	done := make(chan struct{})
	go func() { a.close(); a.close(); close(done) }()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("shared discovery shutdown deadlocked")
	}
}

func TestUDPDiscoveryDisabledAndBindFailureReleaseDatabase(t *testing.T) {
	if d, err := listenUDPDiscovery(Config{}, nil, nil); d != nil || err != nil {
		t.Fatal("default opened discovery", err)
	}
	blocker, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer blocker.Close()
	key, _ := gethcrypto.GenerateKey()
	cfg := Config{DiscoveryV5: true, DiscoveryPort: blocker.LocalAddr().(*net.UDPAddr).Port, DiscoveryDatabase: filepath.Join(t.TempDir(), "discovery")}
	tcp := &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)}
	if d, err := listenUDPDiscovery(cfg, key, tcp); err == nil || d != nil {
		t.Fatal("occupied UDP port accepted")
	}
	blocker.Close()
	d, err := listenUDPDiscovery(cfg, key, tcp)
	if err != nil {
		t.Fatal("bind failure retained database lock", err)
	}
	defer d.close()
}

func TestDiscoveredCandidatesBoundedConcurrentAndMonotonic(t *testing.T) {
	table := NewNodeTable()
	static := &Node{ID: "static", TCP: 1}
	if err := table.AddStatic(static); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := range 1000 {
		wg.Add(1)
		go func(i int) { defer wg.Done(); table.addDiscovered(&Node{ID: NodeID(fmt.Sprint(i)), TCP: 2}, 1, 32) }(i)
	}
	wg.Wait()
	if table.Len() != 32 {
		t.Fatalf("candidate bound: %d", table.Len())
	}
	if table.addDiscovered(&Node{ID: static.ID, TCP: 99}, 999, 32) || table.Get(static.ID).TCP != 1 {
		t.Fatal("discovery overwrote static endpoint")
	}
	var candidate *Node
	for _, n := range table.AllNodes() {
		if n.ID != static.ID {
			candidate = n
			break
		}
	}
	if candidate == nil {
		t.Fatal("no discovered candidate")
	}
	if !table.addDiscovered(&Node{ID: candidate.ID, TCP: 3}, 2, 32) {
		t.Fatal("newer ENR rejected at full capacity")
	}
	if table.addDiscovered(&Node{ID: candidate.ID, TCP: 4}, 1, 32) || table.Get(candidate.ID).TCP != 3 {
		t.Fatal("stale ENR replaced current endpoint")
	}
}
