package p2p

import (
	"crypto/ecdsa"
	"encoding/hex"
	"fmt"
	"net"
	"strings"
	"sync"

	gethcrypto "github.com/ethereum/go-ethereum/crypto"
	gethdiscover "github.com/ethereum/go-ethereum/p2p/discover"
	"github.com/ethereum/go-ethereum/p2p/enode"
	"github.com/ethereum/go-ethereum/p2p/enr"
)

// udpDiscovery delegates authenticated discovery and EIP-778 record handling to
// the pinned geth implementation. It shares the persisted RLPx identity.
type udpDiscovery struct {
	db        *enode.DB
	local     *enode.LocalNode
	conn      *net.UDPConn
	v4        *gethdiscover.UDPv4
	v5        *gethdiscover.UDPv5
	iterators []enode.Iterator
	once      sync.Once
}

func listenUDPDiscovery(cfg Config, key *ecdsa.PrivateKey, tcp net.Addr) (_ *udpDiscovery, err error) {
	if !cfg.DiscoveryV4 && !cfg.DiscoveryV5 {
		return nil, nil
	}
	if key == nil {
		return nil, fmt.Errorf("discovery requires an RLPx identity")
	}
	address, ok := tcp.(*net.TCPAddr)
	if !ok {
		return nil, fmt.Errorf("discovery requires a TCP listen address")
	}
	d := &udpDiscovery{}
	defer func() {
		if err != nil {
			d.close()
		}
	}()
	d.db, err = enode.OpenDB(cfg.DiscoveryDatabase)
	if err != nil {
		return nil, fmt.Errorf("discovery database: %w", err)
	}
	d.local = enode.NewLocalNode(d.db, key)
	ip := cfg.ExternalIP
	if ip == nil {
		ip = address.IP
	}
	if ip == nil || ip.IsUnspecified() {
		ip = net.IPv4(127, 0, 0, 1)
	}
	d.local.SetFallbackIP(ip)
	if cfg.ExternalIP != nil {
		d.local.SetStaticIP(cfg.ExternalIP)
	}
	d.local.Set(enr.TCP(address.Port))
	port := cfg.DiscoveryPort
	if port == 0 {
		port = address.Port
	}
	d.conn, err = net.ListenUDP("udp", &net.UDPAddr{IP: address.IP, Port: port})
	if err != nil {
		return nil, fmt.Errorf("discovery UDP listen: %w", err)
	}
	d.local.SetFallbackUDP(d.conn.LocalAddr().(*net.UDPAddr).Port)
	var bootnodes []*enode.Node
	for _, raw := range strings.Split(cfg.BootstrapNodes, ",") {
		if raw = strings.TrimSpace(raw); raw == "" {
			continue
		}
		node, parseErr := enode.Parse(enode.ValidSchemes, raw)
		if parseErr != nil {
			return nil, fmt.Errorf("discovery bootnode: %w", parseErr)
		}
		bootnodes = append(bootnodes, node)
	}
	var shared gethdiscover.UDPConn = d.conn
	var unhandled chan gethdiscover.ReadPacket
	if cfg.DiscoveryV4 && cfg.DiscoveryV5 {
		unhandled = make(chan gethdiscover.ReadPacket, 100)
		shared = &gethdiscover.SharedUDPConn{UDPConn: d.conn, Unhandled: unhandled}
	}
	if cfg.DiscoveryV4 {
		d.v4, err = gethdiscover.ListenV4(d.conn, d.local, gethdiscover.Config{PrivateKey: key, Bootnodes: bootnodes, Unhandled: unhandled})
		if err != nil {
			return nil, err
		}
		d.iterators = append(d.iterators, d.v4.RandomNodes())
	}
	if cfg.DiscoveryV5 {
		d.v5, err = gethdiscover.ListenV5(shared, d.local, gethdiscover.Config{PrivateKey: key, Bootnodes: bootnodes})
		if err != nil {
			return nil, err
		}
		d.iterators = append(d.iterators, d.v5.RandomNodes())
	}
	return d, nil
}

func (d *udpDiscovery) close() {
	if d == nil {
		return
	}
	d.once.Do(func() {
		for _, iterator := range d.iterators {
			iterator.Close()
		}
		// V4 owns the shared socket and closes V5's unhandled-packet channel.
		if d.v4 != nil {
			d.v4.Close()
		}
		if d.v5 != nil {
			d.v5.Close()
		}
		if d.conn != nil {
			_ = d.conn.Close()
		}
		if d.db != nil {
			d.db.Close()
		}
	})
}

func (srv *Server) discoverPeers(iterator enode.Iterator) {
	defer srv.wg.Done()
	for iterator.Next() {
		select {
		case <-srv.quit:
			return
		default:
		}
		remote := iterator.Node()
		if remote == nil || remote.Pubkey() == nil || remote.TCP() == 0 || remote.IP() == nil || remote.ID() == srv.discovery.local.ID() {
			continue
		}
		id := NodeID(hex.EncodeToString(gethcrypto.FromECDSAPub(remote.Pubkey())[1:]))
		srv.nodes.addDiscovered(&Node{ID: id, IP: remote.IP(), TCP: uint16(remote.TCP()), UDP: uint16(remote.UDP())}, remote.Seq(), 256)
	}
}
