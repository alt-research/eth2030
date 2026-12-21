package eth

import (
	"errors"
	"fmt"
	"log"
	"sync"

	"github.com/eth2030/eth2030/core/types"
	"github.com/eth2030/eth2030/crypto"
	"github.com/eth2030/eth2030/p2p"
	"github.com/eth2030/eth2030/p2p/ethproto"
	"github.com/eth2030/eth2030/rlp"
	ethsync "github.com/eth2030/eth2030/sync"
)

var (
	ErrIncompatibleVersion   = errors.New("eth: incompatible protocol version")
	ErrNetworkIDMismatch     = errors.New("eth: network ID mismatch")
	ErrGenesisMismatch       = errors.New("eth: genesis block mismatch")
	ErrReceiptsBlockUnknown  = errors.New("eth: receipts block unknown")
	ErrReceiptsCountMismatch = errors.New("eth: partial receipts count mismatch")
	ErrReceiptsTooLarge      = errors.New("eth: partial receipt exceeds transaction gas bound")
	ErrReceiptsTotalTooLarge = errors.New("eth: partial receipts exceed block gas limit")
	ErrBALHashMismatch       = errors.New("eth: BAL does not match block-access-list-hash")
	ErrBALUnavailable        = errors.New("eth: block access list unavailable")
)

// SyncNotifier is an optional callback interface for triggering sync on
// new block announcements.
type SyncNotifier interface {
	OnNewBlock(peerID string, blockNum uint64)
}

// Handler implements the eth protocol message handling. It connects
// incoming P2P messages to the blockchain and transaction pool.
type Handler struct {
	pq8288Enabled       bool // Immutable after startup; selects private eth/73 and eth/74.
	publicProofFetch    PublicProofFetch
	mode5ProofTransport bool // Independent genesis, same generic proof-history packets.

	dependencyEnabled8504 bool
	dependencyMu8504      sync.RWMutex
	dependencyPeers8504   map[string]*dependencyPeer8504
	chain                 Blockchain
	txPool                TxPool
	networkID             uint64
	peers                 *p2p.PeerSet

	ethPeersMu           sync.RWMutex
	ethPeers             map[string]*EthPeer // peer ID → EthPeer, for tx broadcast
	syncMu               sync.Mutex
	syncRequests         map[syncRequestKey]*syncRequest
	forkchoiceControlled bool

	// Optional sync notifier triggered by NewBlock messages.
	syncNotifier SyncNotifier

	// Optional downloader for responding to header/body requests
	// received as responses (from sync).
	downloader *ethsync.Downloader

	// Optional providers for eth/70 and eth/71 message handling.
	receiptProvider    ReceiptProvider
	accessListProvider AccessListProvider

	// onBlockInserted is called after a P2P block is successfully inserted.
	// Used to reset the tx pool so stale confirmed txs are evicted.
	onBlockInserted func()
	relay           *sparseRelay
}

// NewHandler creates a new eth protocol handler.
func NewHandler(chain Blockchain, txPool TxPool, networkID uint64) *Handler {
	h := &Handler{
		chain:     chain,
		txPool:    txPool,
		networkID: networkID,
		peers:     p2p.NewPeerSet(),
		ethPeers:  make(map[string]*EthPeer),
	}
	h.relay = newSparseRelay(txPool)
	if provider, ok := chain.(ReceiptProvider); ok {
		h.receiptProvider = provider
	}
	if source, ok := chain.(balChainReader); ok {
		h.accessListProvider = chainBALProvider{source}
	}
	return h
}

// SetSyncNotifier configures an optional callback for new block events.
func (h *Handler) SetSyncNotifier(sn SyncNotifier) {
	h.syncNotifier = sn
}

func (h *Handler) SetForkchoiceControlled(enabled bool) { h.forkchoiceControlled = enabled }

// SetOnBlockInserted registers a callback invoked after a P2P block is
// successfully inserted. Typically used to reset the tx pool.
func (h *Handler) SetOnBlockInserted(fn func()) {
	h.onBlockInserted = fn
}

// SetDownloader configures the downloader for the handler.
func (h *Handler) SetDownloader(dl *ethsync.Downloader) {
	h.downloader = dl
}

// SetReceiptProvider configures the receipt provider for eth/70 partial receipts.
func (h *Handler) SetReceiptProvider(rp ReceiptProvider) {
	h.receiptProvider = rp
}

// SetAccessListProvider configures the BAL provider for eth/71 access list exchange.
func (h *Handler) SetAccessListProvider(alp AccessListProvider) {
	h.accessListProvider = alp
}

// Peers returns the handler's peer set.
func (h *Handler) Peers() *p2p.PeerSet {
	return h.peers
}

// BroadcastTransactions announces the given transactions to all connected peers
// via NewPooledTransactionHashes (0x08). Peers that don't have the transactions
// will follow up with GetPooledTransactions (0x09). Called after a local
// eth_sendRawTransaction so the tx propagates to the rest of the network.
func (h *Handler) BroadcastTransactions(txs []*types.Transaction) {
	h.announceTransactions(txs, "")
}

// announceTransactions sends NewPooledTransactionHashes (0x08) for the given
// transactions to all connected peers, excluding the peer with id excludeID
// (to avoid echoing a tx back to the peer that originally sent it).
func (h *Handler) announceTransactions(txs []*types.Transaction, excludeID string) {
	h.announceDependencies8504(txs, excludeID)
	if len(txs) == 0 {
		return
	}
	h.ethPeersMu.RLock()
	defer h.ethPeersMu.RUnlock()
	for id, ep := range h.ethPeers {
		if id == excludeID {
			continue
		}
		if err := h.sendRelayAnnouncement(ep, txs); err != nil {
			log.Printf("eth: announce tx hashes to peer %s: %v", ep.ID(), err)
		}
	}
}

// Chain returns the handler's blockchain.
func (h *Handler) Chain() Blockchain {
	return h.chain
}

// Protocol returns a p2p.Protocol that can be registered with the P2P server.
func (h *Handler) Protocol() p2p.Protocol { return h.protocol(ETH72) }

// Protocols advertises all compatible wire versions; the P2P server chooses
// the highest common version before any version-specific status is sent.
func (h *Handler) Protocols() []p2p.Protocol {
	protocols := []p2p.Protocol{h.protocol(ETH72), h.protocol(ETH71), h.protocol(ETH70), h.protocol(ETH69), h.protocol(ETH68)}
	if h.dependencyProofsEnabled() {
		protocols = append([]p2p.Protocol{h.protocol(ETH74), h.protocol(ETH73)}, protocols...)
	}
	if h.dependencyEnabled8504 {
		protocols = append(protocols, h.dependencyProtocol8504())
	}
	return protocols
}
func (h *Handler) protocol(version uint32) p2p.Protocol {
	length := uint64(17)
	if version >= ETH69 {
		length = 18
	}
	if version >= ETH71 {
		length = 20
	}
	if version >= ETH72 {
		length = 22
	}
	if version >= ETH74 {
		length = 24
	}
	return p2p.Protocol{Name: "eth", Version: uint(version), Length: length, Run: func(peer *p2p.Peer, t p2p.Transport) error { return h.runPeerVersion(peer, t, version) }}
}

// runPeer is called by the P2P server for each connected peer.
// It performs the handshake and then enters the message loop.
func (h *Handler) runPeer(peer *p2p.Peer, t p2p.Transport) error {
	return h.runPeerVersion(peer, t, ETH68)
}

func (h *Handler) runPeerVersion(peer *p2p.Peer, t p2p.Transport, version uint32) error {
	ethPeer := NewEthPeer(peer, t)
	defer close(ethPeer.done)

	// Build local status.
	head := h.chain.CurrentBlock()
	genesis := h.chain.Genesis()
	status := &p2p.StatusData{
		ProtocolVersion: version,
		NetworkID:       h.networkID,
		TD:              head.Difficulty(),
		Head:            head.Hash(),
		Genesis:         genesis.Hash(),
	}
	blocks, times, checkForks := h.forkSchedule()
	status.ForkID = ethproto.CalcForkIDWithTime(genesis.Hash(), genesis.Time(), head.NumberU64(), head.Time(), blocks, times)

	// Handshake.
	var remoteStatus *p2p.StatusData
	var err error
	if version >= ETH69 {
		earliest := uint64(0)
		if history, ok := h.chain.(interface{ HistoryOldestBlock() uint64 }); ok {
			earliest = history.HistoryOldestBlock()
		}
		remoteStatus, err = ethPeer.handshake69(status69{version, h.networkID, genesis.Hash(), status.ForkID, earliest, head.NumberU64(), head.Hash()})
	} else {
		remoteStatus, err = ethPeer.Handshake(status)
	}
	if err != nil {
		return err
	}
	if checkForks {
		if err := ethproto.ValidateForkID(remoteStatus.ForkID, genesis.Hash(), genesis.Time(), head.NumberU64(), head.Time(), blocks, times); err != nil {
			return err
		}
	}

	// Register peer.
	if err := h.peers.Register(peer); err != nil {
		return err
	}
	h.ethPeersMu.Lock()
	h.ethPeers[peer.ID()] = ethPeer
	h.ethPeersMu.Unlock()
	defer func() {
		h.peers.Unregister(peer.ID())
		h.relay.mu.Lock()
		for key := range h.relay.requests {
			if key.peer == peer.ID() {
				delete(h.relay.requests, key)
			}
		}
		for _, record := range h.relay.records {
			delete(record.peers, peer.ID())
		}
		h.relay.mu.Unlock()
		h.ethPeersMu.Lock()
		delete(h.ethPeers, peer.ID())
		h.ethPeersMu.Unlock()
	}()

	// Keep range notifications off the canonical-head/FCU hot path.
	if version >= ETH69 {
		go ethPeer.runRangeUpdates()
	}
	if version >= ETH72 {
		go h.runSparseRelay(ethPeer)
	}
	// Message loop.
	return h.handleMessages(ethPeer)
}

// handleMessages reads and dispatches messages from the peer.
func (h *Handler) handleMessages(ep *EthPeer) error {
	for {
		msg, err := ep.transport.ReadMsg()
		if err != nil {
			return err
		}
		if err := h.handleMsg(ep, msg); err != nil {
			return err
		}
	}
}

// HandleMsg dispatches a single message to the appropriate handler.
// Exported for testing.
func (h *Handler) HandleMsg(ep *EthPeer, msg p2p.Msg) error {
	return h.handleMsg(ep, msg)
}

func (h *Handler) handleMsg(ep *EthPeer, msg p2p.Msg) error {
	if len(msg.Payload) > MaxMessageSize {
		return ErrMessageTooLarge
	}
	switch msg.Code {
	case GetDependencyProofsMsg:
		return h.handleGetDependencyProofs(ep, msg)
	case DependencyProofsMsg:
		return h.handleDependencyProofs(ep, msg)
	case GetCellsMsg:
		return h.handleGetCells(ep, msg)
	case CellsMsg:
		return h.handleCells(ep, msg)
	case p2p.StatusMsg:
		return fmt.Errorf("eth: unexpected status message after handshake")

	case p2p.GetBlockHeadersMsg:
		return h.handleGetBlockHeaders(ep, msg)

	case p2p.BlockHeadersMsg:
		return h.handleBlockHeaders(ep, msg)

	case p2p.GetBlockBodiesMsg:
		return h.handleGetBlockBodies(ep, msg)

	case p2p.BlockBodiesMsg:
		return h.handleBlockBodies(ep, msg)

	case p2p.NewBlockHashesMsg:
		return h.handleNewBlockHashes(ep, msg)

	case p2p.NewBlockMsg:
		return h.handleNewBlock(ep, msg)

	case p2p.TransactionsMsg:
		return h.handleTransactions(ep, msg)

	case p2p.NewPooledTransactionHashesMsg:
		return h.handleNewPooledTransactionHashes(ep, msg)

	case p2p.GetPooledTransactionsMsg:
		return h.handleGetPooledTransactions(ep, msg)

	case p2p.PooledTransactionsMsg:
		return h.handlePooledTransactions(ep, msg)

	case p2p.GetReceiptsMsg:
		if ep.Peer().Version() == ETH68 {
			return h.handleGetReceipts68(ep, msg)
		}
		if ep.Peer().Version() == ETH69 {
			return h.handleGetReceipts69(ep, msg)
		}
		return h.handleGetReceiptsV70(ep, msg)

	case p2p.ReceiptsMsg:
		return h.consumeReceipts(ep, msg)

	case blockRangeUpdateMsg:
		return h.handleBlockRange(ep, msg)

	case p2p.GetBlockAccessListsMsg:
		if ep.Peer().Version() < ETH71 {
			return fmt.Errorf("BAL message requires eth/71")
		}
		return h.handleGetBlockAccessLists(ep, msg)

	case p2p.BlockAccessListsMsg:
		if ep.Peer().Version() < ETH71 {
			return fmt.Errorf("BAL message requires eth/71")
		}
		return h.handleBlockAccessLists(ep, msg)

	default:
		log.Printf("eth: ignoring unknown message code 0x%02x from %s", msg.Code, ep.ID())
		return nil
	}
}

// HandleGetBlockHeaders responds to a header request by looking up blocks
// in the local chain and returning their headers. Exported for use by
// sync adapters.
func (h *Handler) HandleGetBlockHeaders(origin p2p.HashOrNumber, amount, skip uint64, reverse bool) []*types.Header {
	return h.collectHeaders(p2p.GetBlockHeadersRequest{
		Origin:  origin,
		Amount:  amount,
		Skip:    skip,
		Reverse: reverse,
	})
}

// HandleGetBlockBodies retrieves block bodies for the given hashes from
// the local chain. Exported for use by sync adapters.
func (h *Handler) HandleGetBlockBodies(hashes []types.Hash) []*types.Body {
	var bodies []*types.Body
	count := len(hashes)
	if count > MaxBodies {
		count = MaxBodies
	}

	for _, hash := range hashes[:count] {
		block := h.chain.GetBlock(hash)
		if block == nil {
			// Return an empty body to keep index alignment.
			bodies = append(bodies, &types.Body{})
			continue
		}
		bodies = append(bodies, block.Body())
	}
	return bodies
}

// HandleNewBlock processes a new block announcement and optionally triggers
// a sync if the announced block is higher than our head. Exported for
// testing and external use.
func (h *Handler) HandleNewBlock(peerID string, block *types.Block, td uint64) {
	localHead := h.chain.CurrentBlock().NumberU64()
	remoteNum := block.NumberU64()

	if remoteNum > localHead && h.syncNotifier != nil {
		h.syncNotifier.OnNewBlock(peerID, remoteNum)
	}
}

// handleGetBlockHeaders responds to a block headers request.
func (h *Handler) handleGetBlockHeaders(ep *EthPeer, msg p2p.Msg) error {
	var req p2p.GetBlockHeadersPacket
	if err := decodeMsg(msg, &req); err != nil {
		return err
	}

	headers := h.collectHeaders(req.Request)
	return ep.SendBlockHeaders(req.RequestID, headers)
}

// collectHeaders gathers headers based on the request parameters.
func (h *Handler) collectHeaders(req p2p.GetBlockHeadersRequest) []*types.Header {
	byHash := func(hash types.Hash) *types.Header {
		if source, ok := h.chain.(interface {
			GetHeaderByHash(types.Hash) *types.Header
		}); ok {
			return source.GetHeaderByHash(hash)
		}
		if block := h.chain.GetBlock(hash); block != nil {
			return block.Header()
		}
		return nil
	}
	byNumber := func(number uint64) *types.Header {
		if source, ok := h.chain.(interface{ GetHeaderByNumber(uint64) *types.Header }); ok {
			return source.GetHeaderByNumber(number)
		}
		if block := h.chain.GetBlockByNumber(number); block != nil {
			return block.Header()
		}
		return nil
	}
	amount := req.Amount
	if amount > MaxHeaders {
		amount = MaxHeaders
	}
	var header *types.Header
	if req.Origin.IsHash() {
		header = byHash(req.Origin.Hash)
	} else {
		header = byNumber(req.Origin.Number)
	}
	var headers []*types.Header
	for uint64(len(headers)) < amount && header != nil {
		headers = append(headers, header)
		if req.Skip == ^uint64(0) {
			break
		}
		step := req.Skip + 1
		number := header.Number.Uint64()
		canonical := byNumber(number)
		onCanonical := canonical != nil && canonical.Hash() == header.Hash()
		if req.Reverse {
			if number < step {
				break
			}
			if !req.Origin.IsHash() || onCanonical {
				header = byNumber(number - step)
			} else {
				if step > MaxHeaders {
					break
				}
				for j := uint64(0); j < step && header != nil; j++ {
					header = byHash(header.ParentHash)
				}
			}
		} else {
			if number > ^uint64(0)-step || !onCanonical {
				break
			}
			header = byNumber(number + step)
		}
	}
	return headers
}

// handleBlockHeaders processes a received block headers response.
func (h *Handler) handleBlockHeaders(ep *EthPeer, msg p2p.Msg) error {
	var pkt p2p.BlockHeadersPacket
	if err := decodeMsg(msg, &pkt); err != nil {
		return err
	}
	h.deliverSyncResponse(ep, pkt.RequestID, p2p.BlockHeadersMsg, syncResponse{headers: pkt.Headers})
	log.Printf("eth: received %d headers from %s (req %d)", len(pkt.Headers), ep.ID(), pkt.RequestID)
	return nil
}

// handleGetBlockBodies responds to a block bodies request.
func (h *Handler) handleGetBlockBodies(ep *EthPeer, msg p2p.Msg) error {
	var req p2p.GetBlockBodiesPacket
	if err := decodeMsg(msg, &req); err != nil {
		return err
	}

	var bodies []*p2p.BlockBody
	count := len(req.Hashes)
	if count > MaxBodies {
		count = MaxBodies
	}

	for _, hash := range req.Hashes[:count] {
		block := h.chain.GetBlock(hash)
		if block == nil {
			continue
		}
		bodies = append(bodies, &p2p.BlockBody{
			DependencyWitnesses: block.DependencyWitnesses8504(),
			Transactions:        block.Transactions(),
			Uncles:              block.Uncles(),
			Withdrawals:         block.Withdrawals(),
		})
	}
	return ep.SendBlockBodies(req.RequestID, bodies)
}

// handleBlockBodies processes a received block bodies response.
func (h *Handler) handleBlockBodies(ep *EthPeer, msg p2p.Msg) error {
	var pkt p2p.BlockBodiesPacket
	if err := decodeMsg(msg, &pkt); err != nil {
		return err
	}
	log.Printf("eth: received %d bodies from %s (req %d)", len(pkt.Bodies), ep.ID(), pkt.RequestID)
	h.deliverSyncResponse(ep, pkt.RequestID, p2p.BlockBodiesMsg, syncResponse{bodies: pkt.Bodies})
	return nil
}

// handleNewBlockHashes processes new block hash announcements.
func (h *Handler) handleNewBlockHashes(ep *EthPeer, msg p2p.Msg) error {
	if h.forkchoiceControlled {
		return nil
	}
	var entries []p2p.NewBlockHashesEntry
	if err := decodeMsg(msg, &entries); err != nil {
		return err
	}

	// Mark blocks we don't have for fetching.
	for _, entry := range entries {
		if !h.chain.HasBlock(entry.Hash) {
			log.Printf("eth: new block hash %s (#%d) from %s", entry.Hash.Hex(), entry.Number, ep.ID())
		}
	}
	return nil
}

// handleNewBlock processes a full new block announcement.
func (h *Handler) handleNewBlock(ep *EthPeer, msg p2p.Msg) error {
	if h.forkchoiceControlled {
		return nil
	}
	data, err := decodeNewBlock(msg)
	if err != nil {
		return err
	}

	if data.Block == nil {
		return fmt.Errorf("eth: nil block in NewBlock from %s", ep.ID())
	}

	// Update peer's head.
	ep.peer.SetHead(data.Block.Hash(), data.TD)

	// Notify sync manager if the block is higher than our head.
	h.HandleNewBlock(ep.ID(), data.Block, data.Block.NumberU64())

	// Try to insert the block.
	if err := h.chain.InsertBlock(data.Block); err != nil {
		log.Printf("eth: failed to insert block #%d from %s: %v", data.Block.NumberU64(), ep.ID(), err)
		return nil // don't disconnect on insert failure
	}

	// Evict confirmed transactions so the pool stays in sync with the new head.
	if h.onBlockInserted != nil {
		h.onBlockInserted()
	}

	log.Printf("eth: imported block #%d from %s", data.Block.NumberU64(), ep.ID())
	return nil
}

// handleTransactions processes received transactions and adds them to the pool.
func (h *Handler) handleTransactions(ep *EthPeer, msg p2p.Msg) error {
	txs, err := decodeTransactions(msg)
	if err != nil {
		return err
	}
	var added []*types.Transaction
	for _, tx := range txs {
		if err := h.txPool.AddRemote(tx); err != nil {
			// Non-fatal: log and continue with remaining transactions.
			log.Printf("eth: rejected tx %s from %s: %v", tx.Hash().Hex(), ep.ID(), err)
			continue
		}
		added = append(added, tx)
	}
	// Re-announce successfully added txs to other peers (excluding sender).
	if len(added) > 0 {
		h.announceTransactions(added, ep.ID())
	}
	return nil
}

// handleNewPooledTransactionHashes processes a NewPooledTransactionHashes (0x08)
// announcement from a peer. For any hashes not already in our pool, request
// the full transaction bodies via GetPooledTransactions (0x09).
func (h *Handler) handleNewPooledTransactionHashes(ep *EthPeer, msg p2p.Msg) error {
	if ep.Peer().Version() >= ETH72 {
		return h.handleSparseAnnouncement(ep, msg)
	}
	var ann NewPooledTxHashesMsg68
	if err := decodeMsg(msg, &ann); err != nil {
		return err
	}

	if len(ann.Hashes) > 4096 || len(ann.Types) != len(ann.Hashes) || len(ann.Sizes) != len(ann.Hashes) {
		return errors.New("invalid transaction announcement dimensions")
	}
	var unknown []types.Hash
	announced := make(map[types.Hash]relayTxInfo)
	seen := make(map[types.Hash]bool)
	for i, hash := range ann.Hashes {
		if ann.Sizes[i] == 0 || ann.Sizes[i] > MaxMessageSize {
			return errors.New("invalid transaction announcement size")
		}
		if seen[hash] || !relayKnownType(ann.Types[i]) {
			continue
		}
		seen[hash] = true
		if h.txPool.Get(hash) == nil {
			unknown = append(unknown, hash)
			announced[hash] = relayTxInfo{ann.Types[i], ann.Sizes[i]}
		}
	}
	if len(unknown) == 0 {
		return nil
	}
	return h.requestAnnouncedTransactions(ep, unknown, announced)
}

// handleGetPooledTransactions responds to a GetPooledTransactions (0x09) request
// by returning the requested transactions from our pool via PooledTransactions (0x0a).
func (h *Handler) handleGetPooledTransactions(ep *EthPeer, msg p2p.Msg) error {
	if ep.Peer().Version() >= ETH72 {
		return h.handleGetSparsePooled(ep, msg)
	}
	var req p2p.GetPooledTransactionsPacket
	if err := decodeMsg(msg, &req); err != nil {
		return err
	}
	if len(req.Hashes) > 256 {
		return errors.New("too many pooled transaction hashes")
	}
	var txs []*types.Transaction
	size := 64
	seen := make(map[types.Hash]bool)
	for _, hash := range req.Hashes {
		if seen[hash] {
			continue
		}
		seen[hash] = true
		if tx := h.txPool.Get(hash); tx != nil {
			if tx.HasDependencies8504() || tx.HasDependencyFrames8288() {
				continue
			}
			raw, err := types.EncodePooledTransaction(tx)
			if err != nil {
				return err
			}
			if size+len(raw)+8 > CellResponseLimit {
				break
			}
			size += len(raw) + 8
			txs = append(txs, tx)
		}
	}
	return ep.SendPooledTransactions(txs, req.RequestID)
}

// handlePooledTransactions processes a PooledTransactions (0x0a) response from
// a peer and adds any new transactions to our pool.
func (h *Handler) handlePooledTransactions(ep *EthPeer, msg p2p.Msg) error {
	if ep.Peer().Version() >= ETH72 {
		return h.handleSparsePooled(ep, msg)
	}
	var packet p2p.PooledTransactionsPacket
	if err := decodeMsg(msg, &packet); err != nil {
		return err
	}
	var added []*types.Transaction
	if len(packet.Transactions) > 256 {
		return errors.New("too many pooled transactions")
	}
	req, requestErr := h.takeRelayRequest(ep, packet.RequestID, p2p.PooledTransactionsMsg)
	position := 0
	for _, tx := range packet.Transactions {
		h.bindProofTransaction(tx)
		_, frame := tx.Inner().(*types.FrameTx8141)
		advertised, wasAdvertised := req.announced[tx.Hash()]
		if frame || (wasAdvertised && advertised.kind == types.FrameTxType) {
			if requestErr != nil {
				return requestErr
			}
			for position < len(req.hashes) && req.hashes[position] != tx.Hash() {
				position++
			}
			if position == len(req.hashes) {
				return errors.New("unrequested or reordered Frame response")
			}
			position++
			if err := validateRelayFrameMetadata(req, tx); err != nil {
				return err
			}
		}
		if err := h.txPool.AddRemote(tx); err == nil {
			added = append(added, tx)
		}
	}
	if len(added) > 0 {
		h.announceTransactions(added, ep.ID())
	}
	return nil
}

// handleGetReceiptsV70 responds to an eth/70 GetReceipts (0x0f) request
// (EIP-7975). Receipts of the first requested block before
// firstBlockReceiptIndex are omitted. When the response would exceed the
// byte budget, the last served block's list is truncated and
// lastBlockIncomplete is set so the client can page the remainder.
func (h *Handler) handleGetReceiptsV70(ep *EthPeer, msg p2p.Msg) error {
	var req p2p.GetReceiptsPacketV70
	if err := decodeMsg(msg, &req); err != nil {
		return err
	}

	if h.receiptProvider == nil {
		return ep.SendReceiptsV70(req.RequestID, false, nil)
	}

	var pages [][]*types.Receipt
	lastIncomplete := false
	budget := int64(MaxReceiptsResponseSize)
	for i, hash := range req.Hashes {
		if i >= MaxBodies {
			break
		}
		receipts := h.receiptProvider.GetReceipts(hash)
		if receipts == nil {
			block := h.chain.GetBlock(hash)
			if block == nil || len(block.Transactions()) > 0 {
				break
			}
		}
		if receipts == nil {
			receipts = []*types.Receipt{}
		}
		// Omit receipts of the first block before the requested index.
		if i == 0 && req.FirstBlockReceiptIndex > 0 {
			if req.FirstBlockReceiptIndex >= uint64(len(receipts)) {
				receipts = nil
			} else {
				receipts = receipts[req.FirstBlockReceiptIndex:]
			}
		}
		// Serve as many receipts as the byte budget allows.
		page := make([]*types.Receipt, 0, len(receipts))
		for _, r := range receipts {
			enc, err := rlp.EncodeToBytes(r)
			if err != nil {
				continue
			}
			if int64(len(enc)) > budget {
				lastIncomplete = true
				break
			}
			budget -= int64(len(enc))
			page = append(page, r)
		}
		pages = append(pages, page)
		if lastIncomplete {
			break
		}
	}

	return ep.SendReceiptsV70(req.RequestID, lastIncomplete, pages)
}

// ValidatePartialReceipts applies the EIP-7975 sanity checks to a partial
// (lastBlockIncomplete=1) receipt list for the given block:
//
//  1. the delivered count matches the block's transaction count,
//  2. each receipt's encoded size fits within gasLimit/8 of its
//     transaction (bounded by the EIP-7825 transaction gas cap),
//  3. the total downloaded size stays within the block gas limit
//     allowance (1 byte per gas).
func ValidatePartialReceipts(block *types.Block, receipts []*types.Receipt) error {
	if block == nil {
		return ErrReceiptsBlockUnknown
	}
	txs := block.Transactions()
	if len(receipts) != len(txs) {
		return fmt.Errorf("%w: %d receipts for %d transactions",
			ErrReceiptsCountMismatch, len(receipts), len(txs))
	}
	total := 0
	for i, r := range receipts {
		enc, err := rlp.EncodeToBytes(r)
		if err != nil {
			return fmt.Errorf("receipt %d encode: %w", i, err)
		}
		maxSize := int64(txs[i].Gas()) / 8
		if maxSize <= 0 {
			maxSize = 1
		}
		if int64(len(enc)) > maxSize {
			return fmt.Errorf("%w: receipt %d is %d bytes, gas limit allows %d",
				ErrReceiptsTooLarge, i, len(enc), maxSize)
		}
		total += len(enc)
	}
	if int64(total) > int64(block.GasLimit()) {
		return fmt.Errorf("%w: %d bytes exceed the block gas limit %d",
			ErrReceiptsTotalTooLarge, total, block.GasLimit())
	}
	return nil
}

// handleGetBlockAccessLists responds to an eth/71 GetBlockAccessLists
// (0x12) request (EIP-8159). Each element of the response corresponds to a
// requested block hash in order; unavailable BALs are served as the RLP
// empty list (0xc0). The soft response limit is 10 MiB.
func (h *Handler) handleGetBlockAccessLists(ep *EthPeer, msg p2p.Msg) error {
	var req p2p.GetBlockAccessListsPacket
	if err := decodeMsg(msg, &req); err != nil {
		return err
	}

	count := len(req.BlockHashes)
	if count > MaxAccessLists {
		count = MaxAccessLists
	}

	emptyList := []byte{0xc0}
	accessLists := make([][]byte, 0, count)
	budget := int64(MaxReceiptsResponseSize)
	for _, hash := range req.BlockHashes[:count] {
		bal, ok := []byte(emptyList), false
		if h.accessListProvider != nil {
			bal, ok = h.accessListProvider.GetBlockAccessListRLP(hash)
		}
		if !ok || len(bal) == 0 {
			bal = emptyList
		} else if int64(len(bal)) <= budget {
			budget -= int64(len(bal))
		} else {
			// Soft limit reached: serve empty entries for the remainder.
			bal = emptyList
		}
		accessLists = append(accessLists, bal)
	}

	return ep.SendBlockAccessLists(req.RequestID, accessLists)
}

// handleBlockAccessLists processes an eth/71 BlockAccessLists (0x13)
// response (EIP-8159). Clients MUST validate each BAL by comparing
// keccak256(rlp(bal)) against the block-access-list-hash in the
// corresponding block header; mismatching BALs are rejected.
func (h *Handler) handleBlockAccessLists(ep *EthPeer, msg p2p.Msg) error {
	if len(msg.Payload) > MaxReceiptsResponseSize {
		return fmt.Errorf("BAL response too large")
	}
	var pkt p2p.BlockAccessListsPacket
	if err := decodeMsg(msg, &pkt); err != nil {
		return err
	}
	hashes, ok := ep.takeBALRequest(pkt.RequestID)
	if !ok {
		return fmt.Errorf("unsolicited BAL response %d", pkt.RequestID)
	}
	if len(pkt.AccessLists) > len(hashes) {
		return fmt.Errorf("BAL response exceeds requested count")
	}
	type validated struct {
		hash types.Hash
		data []byte
	}
	ready := make([]validated, 0, len(pkt.AccessLists))
	for i, encoded := range pkt.AccessLists {
		block := h.chain.GetBlock(hashes[i])
		if block == nil {
			return ErrReceiptsBlockUnknown
		}
		header := block.Header()
		// c0 also means unavailable. It is a valid empty BAL only when its
		// own hash is the commitment; other unavailable entries are not stored.
		if len(encoded) == 1 && encoded[0] == 0xc0 && (header.BlockAccessListHash == nil || *header.BlockAccessListHash != crypto.Keccak256Hash(encoded)) {
			continue
		}
		if err := ValidateBlockAccessListForHeader(encoded, header); err != nil {
			return err
		}
		ready = append(ready, validated{hashes[i], encoded})
	}
	if consumer, ok := h.chain.(interface {
		StoreBlockAccessListRLP(types.Hash, []byte) error
	}); ok {
		for _, item := range ready {
			if err := consumer.StoreBlockAccessListRLP(item.hash, item.data); err != nil {
				return err
			}
		}
	}
	h.deliverSyncResponse(ep, pkt.RequestID, p2p.BlockAccessListsMsg, syncResponse{bals: pkt.AccessLists})
	return nil
}

// isRLPList reports whether the payload starts with an RLP list header
// (single-byte 0xc0-0xf7 or multi-byte 0xf8+).
func isRLPList(encoded []byte) bool {
	return len(encoded) > 0 && encoded[0] >= 0xc0
}

// ValidateBlockAccessListForHeader validates a received RLP-encoded BAL
// against a specific block header per EIP-8159: keccak256(rlp(bal)) must
// equal the header's block-access-list-hash. Empty encodings mark
// unavailable data and are accepted only for headers without a BAL hash.
func ValidateBlockAccessListForHeader(encoded []byte, header *types.Header) error {
	if header == nil {
		return ErrReceiptsBlockUnknown
	}
	isEmpty := len(encoded) == 0 || (len(encoded) == 1 && encoded[0] == 0xc0)
	if header.BlockAccessListHash == nil {
		if !isEmpty {
			return fmt.Errorf("%w: header has no BAL hash but a BAL was delivered", ErrBALHashMismatch)
		}
		return nil
	}
	if isEmpty && *header.BlockAccessListHash != crypto.Keccak256Hash(encoded) {
		return fmt.Errorf("%w: header requires a BAL, got empty entry", ErrBALHashMismatch)
	}
	if !isRLPList(encoded) {
		return fmt.Errorf("malformed BAL encoding: not an RLP list")
	}
	if got := crypto.Keccak256Hash(encoded); got != *header.BlockAccessListHash {
		return fmt.Errorf("%w: header=%s computed=%s", ErrBALHashMismatch,
			header.BlockAccessListHash.Hex(), got.Hex())
	}
	return nil
}

// PeerFetcher adapts the eth handler to implement the sync.HeaderFetcher
// and sync.BodyFetcher interfaces, enabling the sync package to fetch
// data from the local chain (for testing) or remote peers.
type PeerFetcher struct {
	chain Blockchain
}

// NewPeerFetcher creates a PeerFetcher backed by the given blockchain.
func NewPeerFetcher(chain Blockchain) *PeerFetcher {
	return &PeerFetcher{chain: chain}
}

// FetchHeaders fetches headers from the local chain starting at `from`.
func (pf *PeerFetcher) FetchHeaders(from uint64, count int) ([]*types.Header, error) {
	var headers []*types.Header
	for i := 0; i < count; i++ {
		num := from + uint64(i)
		block := pf.chain.GetBlockByNumber(num)
		if block == nil {
			break
		}
		headers = append(headers, block.Header())
	}
	if len(headers) == 0 {
		return nil, fmt.Errorf("no headers found starting at %d", from)
	}
	return headers, nil
}

// FetchBodies fetches block bodies from the local chain by hash.
func (pf *PeerFetcher) FetchBodies(hashes []types.Hash) ([]*types.Body, error) {
	bodies := make([]*types.Body, 0, len(hashes))
	for _, hash := range hashes {
		block := pf.chain.GetBlock(hash)
		if block == nil {
			// Return empty body to keep alignment.
			bodies = append(bodies, &types.Body{})
			continue
		}
		bodies = append(bodies, block.Body())
	}
	return bodies, nil
}

// decodeMsg is a helper that converts a p2p.Msg to p2p.Message and decodes.
func decodeMsg(msg p2p.Msg, val interface{}) error {
	return p2p.DecodeMessage(p2p.Message{
		Code:    msg.Code,
		Size:    msg.Size,
		Payload: msg.Payload,
	}, val)
}

func (h *Handler) handleGetReceipts68(ep *EthPeer, msg p2p.Msg) error {
	var request p2p.GetReceiptsPacket
	if err := decodeMsg(msg, &request); err != nil {
		return err
	}
	response := &p2p.ReceiptsPacket{RequestID: request.RequestID}
	budget := int64(MaxReceiptsResponseSize)
	for i, hash := range request.Hashes {
		if i >= MaxBodies || budget <= 0 {
			break
		}
		block := h.chain.GetBlock(hash)
		if block == nil {
			continue
		}
		var receipts []*types.Receipt
		if h.receiptProvider != nil {
			receipts = h.receiptProvider.GetReceipts(hash)
		}
		if len(block.Transactions()) > 0 && receipts == nil {
			continue
		}
		var size int64
		for _, receipt := range receipts {
			data, err := receipt.EncodeRLP()
			if err != nil {
				return err
			}
			size += int64(len(data))
		}
		if size > budget && len(response.Receipts) > 0 {
			break
		}
		response.Receipts = append(response.Receipts, receipts)
		budget -= size
	}
	return ep.sendMessage(p2p.ReceiptsMsg, response)
}

type balChainReader interface {
	BlockAccessList(types.Hash) ([]byte, error)
}
type chainBALProvider struct{ source balChainReader }

func (p chainBALProvider) GetBlockAccessListRLP(hash types.Hash) ([]byte, bool) {
	data, err := p.source.BlockAccessList(hash)
	return data, err == nil && len(data) > 0
}

func (h *Handler) handleGetReceipts69(ep *EthPeer, msg p2p.Msg) error {
	var req p2p.GetReceiptsPacket
	if err := decodeMsg(msg, &req); err != nil {
		return err
	}
	response := ethproto.ReceiptsPacketV69{RequestID: req.RequestID}
	budget := MaxReceiptsResponseSize
	if h.receiptProvider != nil {
		for i, hash := range req.Hashes {
			if i >= MaxBodies {
				break
			}
			receipts := h.receiptProvider.GetReceipts(hash)
			if receipts == nil {
				block := h.chain.GetBlock(hash)
				if block == nil || len(block.Transactions()) > 0 {
					break
				}
			}
			encoded, err := (ethproto.ReceiptsPacketV69{Receipts: [][]*types.Receipt{receipts}}).EncodeRLP()
			if err != nil {
				return err
			}
			if len(encoded) > budget {
				break
			}
			budget -= len(encoded)
			response.Receipts = append(response.Receipts, receipts)
		}
	}
	return ep.sendMessage(p2p.ReceiptsMsg, response)
}

func (h *Handler) bindProofTransaction(tx *types.Transaction) {
	if binder, ok := h.txPool.(interface{ BindProofTransaction(*types.Transaction) }); ok {
		binder.BindProofTransaction(tx)
	}
}
