package node

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"expvar"
	"fmt"
	"log/slog"
	"math/big"
	"net"
	"net/http"
	"net/http/pprof"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gorilla/websocket"

	"github.com/eth2030/eth2030/consensus"
	"github.com/eth2030/eth2030/consensus/vdf"
	"github.com/eth2030/eth2030/core/chain"
	coreconfig "github.com/eth2030/eth2030/core/config"
	"github.com/eth2030/eth2030/core/dependency8288"
	"github.com/eth2030/eth2030/core/gigagas"
	mevpkg "github.com/eth2030/eth2030/core/mev"
	"github.com/eth2030/eth2030/core/pq8288"
	"github.com/eth2030/eth2030/core/rawdb"
	"github.com/eth2030/eth2030/core/state"
	"github.com/eth2030/eth2030/core/teragas"
	"github.com/eth2030/eth2030/core/types"
	"github.com/eth2030/eth2030/core/vops"
	"github.com/eth2030/eth2030/crypto"
	"github.com/eth2030/eth2030/crypto/bls"
	dasblobpool "github.com/eth2030/eth2030/das/blobpool"
	dasnetwork "github.com/eth2030/eth2030/das/network"
	dasvalidator "github.com/eth2030/eth2030/das/validator"
	"github.com/eth2030/eth2030/engine"
	"github.com/eth2030/eth2030/eth"
	"github.com/eth2030/eth2030/focil"
	"github.com/eth2030/eth2030/focil/heze"
	"github.com/eth2030/eth2030/light"
	"github.com/eth2030/eth2030/metrics"
	nodebackend "github.com/eth2030/eth2030/node/backend"
	"github.com/eth2030/eth2030/p2p"
	"github.com/eth2030/eth2030/p2p/dnsdisc"
	"github.com/eth2030/eth2030/proofs"
	"github.com/eth2030/eth2030/rpc"
	gasrpc "github.com/eth2030/eth2030/rpc/gas"
	rpcmiddleware "github.com/eth2030/eth2030/rpc/middleware"
	syncbeam "github.com/eth2030/eth2030/sync/beam"
	synccheckpoint "github.com/eth2030/eth2030/sync/checkpoint"
	syncchecksync "github.com/eth2030/eth2030/sync/checksync"
	syncinserter "github.com/eth2030/eth2030/sync/inserter"
	syncrangeproof "github.com/eth2030/eth2030/sync/rangeproof"
	syncsupport "github.com/eth2030/eth2030/sync/support"
	"github.com/eth2030/eth2030/txpool"
	"github.com/eth2030/eth2030/txpool/encrypted"
	txjournal "github.com/eth2030/eth2030/txpool/journal"
	"github.com/eth2030/eth2030/txpool/tracking"
	"github.com/eth2030/eth2030/zkvm/canonicalproof"

	execpkg "github.com/eth2030/eth2030/core/execution"

	epbsbid "github.com/eth2030/eth2030/epbs/bid"
	epbsbuilder "github.com/eth2030/eth2030/epbs/builder"
	epbscommit "github.com/eth2030/eth2030/epbs/commit"
	epbsescrow "github.com/eth2030/eth2030/epbs/escrow"
	epbsmevburn "github.com/eth2030/eth2030/epbs/mevburn"
	epbsslash "github.com/eth2030/eth2030/epbs/slashing"

	rollupanchor "github.com/eth2030/eth2030/rollup/anchor"
	rollupbridge "github.com/eth2030/eth2030/rollup/bridge"
	rollupproof "github.com/eth2030/eth2030/rollup/proof"
	rollupregistry "github.com/eth2030/eth2030/rollup/registry"
	rollupseq "github.com/eth2030/eth2030/rollup/sequencer"

	trieprunestate "github.com/eth2030/eth2030/core/state/pruner"
	"github.com/eth2030/eth2030/core/state/snapshot"
	engineauction "github.com/eth2030/eth2030/engine/auction"
	rpcregistry "github.com/eth2030/eth2030/rpc/registry"
	trieannounce "github.com/eth2030/eth2030/trie/announce"
	trieprune "github.com/eth2030/eth2030/trie/prune"
	triestack "github.com/eth2030/eth2030/trie/stack"

	enginechunking "github.com/eth2030/eth2030/engine/chunking"
	"github.com/eth2030/eth2030/engine/forkchoice"
	"github.com/eth2030/eth2030/p2p/discover"
	"github.com/eth2030/eth2030/p2p/discv5"
	p2pdispatch "github.com/eth2030/eth2030/p2p/dispatch"
	p2pnat "github.com/eth2030/eth2030/p2p/nat"
	p2pnonce "github.com/eth2030/eth2030/p2p/nonce"
	p2pportal "github.com/eth2030/eth2030/p2p/portal"
	p2preqresp "github.com/eth2030/eth2030/p2p/reqresp"
	p2psnap "github.com/eth2030/eth2030/p2p/snap"
	syncbeacon "github.com/eth2030/eth2030/sync/beacon"
	"github.com/eth2030/eth2030/trie/migrate"
	"github.com/eth2030/eth2030/trie/mpt"
	"github.com/eth2030/eth2030/txpool/shared"
)

// Node is the top-level ETH2030 node that manages all subsystems.
var ErrNodeStopped = errors.New("node is stopped; create a new instance to retry")

type Node struct {
	pq8288Runner         *pq8288.Runner
	dependency8288Runner *dependency8288.Runner
	mode5Network         *mode5Network
	canonicalProver      *canonicalproof.Service
	config               *Config
	closed               bool
	listeners            []net.Listener
	background           sync.WaitGroup
	lifecycleCtx         context.Context
	lifecycleCancel      context.CancelFunc

	// Subsystems.
	db            rawdb.Database
	blockchain    *chain.Blockchain
	txPool        *txpool.TxPool
	rpcServer     *rpc.ExtServer
	rpcHandler    *rpc.Server
	wsRPCServer   *rpc.Server
	engineServer  *engine.EngineAPI
	engBackend    *nodebackend.EngineBackend // processor goroutine owner; closed on Stop
	p2pServer     *p2p.Server
	metricsServer *http.Server
	wsServer      *http.Server

	// ETH/68 protocol handler (block/tx exchange with peers).
	ethHandler *eth.Handler

	// Sync engine for downloading blocks from peers.

	// Gas oracle for EIP-1559-aware gas price suggestions.
	gasOracle *gasrpc.GasOracle

	// Encrypted mempool: commit-reveal scheme for MEV protection (Hegotá).
	encryptedProtocol *encrypted.EncryptedMempoolProtocol
	encryptedPool     *encrypted.EncryptedPool

	// Txpool lifecycle tracking: per-account nonce/balance and nonce-gap detection.
	acctTracker  *tracking.AcctTrack
	nonceTracker *tracking.NonceTracker

	// MEV protection: sandwich/frontrun detection + fair ordering (Hegotá).
	mevConfig *mevpkg.MEVProtectionConfig

	// Tx journal for crash-recovery of pending transactions.
	txJournal *txjournal.TxJournal

	// Gigagas gas-rate tracker (M+ north star: 1 Ggas/sec).
	gasRateTracker *gigagas.GasRateTracker

	// RPC rate limiter for per-client/per-method protection.
	rpcRateLimiter *rpcmiddleware.RPCRateLimiter

	// VOPS: validity-only partial statelessness executor (I+ roadmap).
	vopsExecutor *vops.PartialExecutor

	// DAS: data availability network manager and validator (PeerDAS, EIP-7594).
	dasNetMgr    *dasnetwork.DASNetworkManager
	dasValidator *dasvalidator.DAValidator

	// Teragas L2 blob scheduler (1 GByte/sec north star).
	teragasScheduler *teragas.TeragasScheduler

	// VDF randomness consensus (L+ secret proposers).
	vdfConsensus *vdf.VDFConsensus

	// Sync chain inserter with verification metrics.
	chainInserter *syncinserter.ChainInserter

	// Sync support: checkpoint store, checkpoint syncer, progress tracker, and pipeline.
	checkpointStore   *synccheckpoint.CheckpointStore
	checkpointSyncer  *syncchecksync.CheckpointSyncer
	syncProgressTrack *syncsupport.ProgressTracker
	syncPipeline      *syncsupport.SyncPipeline
	rangeProver       *syncrangeproof.RangeProver
	beamSync          *syncbeam.BeamSync

	// Light client subsystem.
	lightClient *light.LightClient

	// DAS sparse blob pool (custody-based pruning, EIP-4844/7594).
	dasBlobPool *dasblobpool.SparseBlobPool

	// ePBS sub-systems (EIP-7732): auction, bid scoring, builder market,
	// commitment chain, escrow, MEV burn tracker, and slashing.
	epbsBid      *epbsbid.BidScoreCalculator
	epbsBuilder  *epbsbuilder.BuilderMarket
	epbsCommit   *epbscommit.CommitmentChain
	epbsEscrow   *epbsescrow.BidEscrow
	epbsMEVBurn  *epbsmevburn.MEVBurnTracker
	epbsSlashing *epbsslash.SlashingEngine

	// Native rollup sub-systems (EIP-8079): anchor contract, bridge,
	// proof generator, rollup registry, and sequencer.
	rollupAnchor   *rollupanchor.Contract
	rollupBridge   *rollupbridge.Bridge
	rollupProof    *rollupproof.MessageProofGenerator
	rollupRegistry *rollupregistry.Registry
	rollupSeq      *rollupseq.Sequencer

	// Engine builder auction (EL-side ePBS slot auction).
	engineAuction *engineauction.BuilderAuction

	// Trie sub-systems: state pruner, stack trie builder, and EIP-8077 announcer.
	statePruner   *trieprunestate.Pruner
	triePruner    *trieprune.StatePruner
	stackTrie     *triestack.StackTrieNodeCollector
	trieAnnouncer *trieannounce.AnnounceBinaryTrie

	// RPC method registry for dynamic routing.
	rpcRegistry *rpcregistry.MethodRegistry

	// P2P sub-systems: NAT traversal, message dispatch, nonce announcer, req/resp.
	natMgr         *p2pnat.NATManager
	p2pDispatch    *p2pdispatch.MessageRouter
	nonceAnnouncer *p2pnonce.NonceAnnouncer
	reqRespMgr     *p2preqresp.ReqRespManager

	// Tx pool shared mempool abstraction.
	sharedPool *shared.SharedMempool

	// Portal network content DB and DHT router.
	portalDB     *p2pportal.ContentDB
	portalRouter *p2pportal.DHTRouter

	// Snap protocol server handler + persistent snapshot tree (disk+diff layers).
	snapHandler  *p2psnap.ServerHandler
	snapshotTree *snapshot.Tree

	// DiscV5 Kademlia DHT for node discovery (alternate standalone impl).
	discV5 *discv5.DiscV5

	// Beacon sync manager and blob recovery.
	executionSync   *syncbeacon.ExecutionSyncer
	historyCancel   context.CancelFunc
	historyDone     chan struct{}
	nativeConsensus *consensus.NodeRuntime
	nativePeers     *nativeConsensusPeers
	nativeObserveMu sync.Mutex
	blobSyncMgr     *syncbeacon.BlobSyncManager

	// Engine payload chunker (streaming large payloads to CL).
	payloadChunker *enginechunking.PayloadChunker

	// MPT → BinaryTrie incremental migrator (EIP-7864 trie migration).
	trieMigrator *migrate.IncrementalMigrator

	// State processor with paymaster slasher wiring (AA-1.3).
	stateProcessor *execpkg.StateProcessor

	// EP-6 BB-1.x: anonymous transaction transport manager.
	transportMgr *p2p.TransportManager

	// Forkchoice state manager: reorg detection, proposer boost, checkpoint tracking.
	fcStateManager *forkchoice.ForkchoiceStateManager
	fcTracker      *forkchoice.ForkchoiceTracker

	// EP-3: STARK mempool P2P subsystem.
	topicMgr         *p2p.TopicManager
	focilILs         *focil.ILStore
	focilGossip      *focil.GossipValidator
	hezeMu           sync.Mutex
	hezeLists        *heze.Store
	hezeView         heze.ConsensusView
	starkAgg         *txpool.STARKAggregator
	starkFrameProver proofs.ValidationFrameProver // non-nil when StarkValidationFrames=true
	currentSlot      atomic.Uint64                // updated on each FCU; used for peer-tick TTL eviction

	mu      sync.Mutex
	running bool
	stop    chan struct{}
}

// New creates a new Node with the given configuration. It initializes
// all subsystems but does not start any network services.
func New(config *Config) (*Node, error) {
	return newWithDatabase(config, func(directory string) (rawdb.Database, error) {
		return rawdb.NewFileDB(directory)
	})
}

// newWithDatabase keeps diagnostic storage injection local to one constructor.
// Normal nodes always use New's unchanged FileDB opener.
func newWithDatabase(config *Config, open func(string) (rawdb.Database, error)) (*Node, error) {
	if config == nil {
		c := DefaultConfig()
		config = &c
	}
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}
	if config.StarkValidationFrames {
		return nil, proofs.ErrFrameProofUnavailable
	}

	// Use canonical hash-to-curve and subgroup-checked pairing in normal builds.
	// The historical pure-Go prototype and its former secret registry are not an oracle.
	blsBackend, err := bls.SelectConsensusBLSBackend(config.BLSBackend)
	if err != nil {
		return nil, err
	}
	crypto.SetBLSBackend(blsBackend)
	slog.Info("BLS backend", "backend", crypto.DefaultBLSBackend().Name())

	// Initialize KZG backend for EIP-4844 blobs and EIP-7594 PeerDAS cell proofs.
	// This is required for computing cell proofs in BlobsBundleV2 (Fulu+).
	kzgBackend, err := bls.NewGoEthKZGBackend()
	if err != nil {
		return nil, fmt.Errorf("initialize Ethereum KZG backend: %w", err)
	}
	slog.Info("KZG backend initialized", "backend", kzgBackend.Name())

	// GAP-5.2: log finality mode selection.
	slog.Info("finality mode", "mode", config.FinalityMode)

	// Auto-generate JWT secret if not provided.
	if err := ensureJWTSecret(config); err != nil {
		return nil, fmt.Errorf("jwt secret: %w", err)
	}

	n := &Node{
		config: config,
		stop:   make(chan struct{}),
	}

	n.lifecycleCtx, n.lifecycleCancel = context.WithCancel(context.Background())

	// Initialize persistent database.
	db, err := open(config.ResolvePath("chaindata"))
	if err != nil {
		return nil, fmt.Errorf("init database: %w", err)
	}
	n.db = db
	initialized := false
	defer func() {
		if !initialized {
			_ = n.Stop()
		}
	}()

	// Initialize genesis state before resolving the genesis block so that
	// SetupGenesisBlock can populate alloc accounts into it.
	memStatedb := state.NewMemoryStateDB()

	// Resolve chain config and genesis block.
	var chainConfig *coreconfig.ChainConfig
	var genesis *types.Block
	if config.GenesisPath != "" {
		genSpec, err := loadGenesisFile(config)
		if err != nil {
			return nil, fmt.Errorf("load genesis file: %w", err)
		}
		chainConfig = genSpec.Config
		// SetupGenesisBlock applies alloc to statedb and sets the correct
		// state root in the genesis header, so our hash matches the CL's.
		genesis = genSpec.SetupGenesisBlock(memStatedb)
		// Derive network ID from genesis chain ID unless the user explicitly
		// passed a non-default value (default is 1; 0 also means "auto").
		if (config.NetworkID == 0 || config.NetworkID == 1) &&
			genSpec.Config != nil && genSpec.Config.ChainID != nil {
			config.NetworkID = genSpec.Config.ChainID.Uint64()
		}
	} else {
		resolved := *chainConfigForNetwork(config.Network)
		chainConfig = &resolved
		// Apply any fork overrides on top of the standard chain config.
		applyForkOverrides(chainConfig, config)
		if err := chainConfig.Validate(); err != nil {
			return nil, fmt.Errorf("invalid network fork schedule: %w", err)
		}
		genesis = makeGenesisBlock()
	}
	// Check persisted authority before NewBlockchain can replay or adopt history.
	if err := checkPersistedChainConfig(n.db, chainConfig); err != nil {
		return nil, fmt.Errorf("chain configuration recovery: %w", err)
	}

	if err := checkPublic8288(config, chainConfig, genesis); err != nil {
		return nil, err
	}
	if chainConfig.IsPublic8288() {
		runner, e := openPublic8288(config, genesis)
		if e != nil {
			return nil, e
		}
		n.dependency8288Runner = runner
	} else if chainConfig.IsDependency8288(genesis.Time()) {
		if config.Dependency8288Worker == "" || config.Dependency8288WorkerSHA256 == "" {
			return nil, errors.New("mode5 genesis requires --dependency8288.worker and its --dependency8288.worker-sha256 receipt")
		}
		jobs := config.Dependency8288WorkerJobs
		if jobs == 0 {
			jobs = 1
		}
		var prover *dependency8288.RemoteProver
		if config.Dependency8288ProverURL != "" {
			token, err := dependency8288.ReadProverTokenFile(config.Dependency8288ProverToken)
			if err != nil {
				return nil, err
			}
			if config.Dependency8288ProverAPI == "v5" {
				prover, err = dependency8288.NewIncrementalRemoteProver(config.Dependency8288ProverURL, token, config.Dependency8288ProverSHA256)
			} else if config.Dependency8288ProverAPI == "v4" {
				prover, err = dependency8288.NewIndependentRemoteProver(config.Dependency8288ProverURL, token, config.Dependency8288ProverSHA256)
			} else {
				receipt := config.Dependency8288ProverSHA256
				if receipt == "" {
					receipt = config.Dependency8288WorkerSHA256
				}
				prover, err = dependency8288.NewRemoteProver(config.Dependency8288ProverURL, token, receipt)
			}
			if err != nil {
				return nil, err
			}
		}
		constructor := dependency8288.NewRunnerWithProver
		if config.Dependency8288WorkerTransport == "framed-v1" {
			constructor = dependency8288.NewPersistentRunnerWithProver
		}
		runner, err := constructor(config.Dependency8288Worker, config.Dependency8288WorkerSHA256, [32]byte(chainConfig.Dependency8288.VerifyingKey), jobs, prover)
		if err != nil {
			if prover != nil {
				prover.Close()
			}
			return nil, err
		}
		n.dependency8288Runner = runner
		slog.Info("mode5 native worker configured", "transport", runner.WorkerTransport(), "jobs", jobs)
	} else if config.Dependency8288WorkerTransport != "" || config.Dependency8288Worker != "" || config.Dependency8288WorkerSHA256 != "" || config.Dependency8288WorkerJobs != 0 || config.Dependency8288ProverURL != "" || config.Dependency8288ProverToken != "" || config.Dependency8288ProverAPI != "" || config.Dependency8288ProverSHA256 != "" {
		return nil, errors.New("mode5 worker flags require the independent dependency8288 genesis profile")
	}
	if chainConfig.IsPQ8288(genesis.Time()) || chainConfig.IsDependency8288(genesis.Time()) && chainConfig.IsPQRequests(genesis.Time()) && !chainConfig.IsNativePQRequests(genesis.Time()) {
		if config.PQ8288Worker == "" || config.PQ8288WorkerSHA256 == "" {
			return nil, errors.New("private PQ8288 genesis requires --pq8288.worker and its --pq8288.worker-sha256 build receipt")
		}
		jobs := config.PQ8288WorkerJobs
		if jobs == 0 {
			jobs = 2
		}
		var prover *pq8288.RemoteProver
		if config.PQ8288ProverURL != "" || config.PQ8288ProverToken != "" {
			token, err := pq8288.ReadProverTokenFile(config.PQ8288ProverToken)
			if err != nil {
				return nil, fmt.Errorf("PQ8288 aggregation service token: %w", err)
			}
			prover, err = pq8288.NewRemoteProver(config.PQ8288ProverURL, token, config.PQ8288WorkerSHA256)
			if err != nil {
				return nil, err
			}
		}
		runner, err := pq8288.NewRunnerWithProver(config.PQ8288Worker, config.PQ8288WorkerSHA256, jobs, prover)
		if err != nil {
			return nil, fmt.Errorf("PQ8288 worker initialization: %w", err)
		}
		n.pq8288Runner = runner
	} else if config.PQ8288Worker != "" || config.PQ8288WorkerSHA256 != "" || config.PQ8288WorkerJobs != 0 || config.PQ8288ProverURL != "" || config.PQ8288ProverToken != "" {
		return nil, errors.New("PQ8288 worker flags require the explicit private genesis profile")
	}

	// Use a TrieStateDB backed by a fast in-memory store when a block DB is
	// available. State uses rawdb.NewMemoryDB() (a Go map) rather than the
	// file-per-key FileDB so that Commit/ClearAllState are O(N) map ops
	// instead of O(N) filesystem calls — critical for storagespam workloads.
	// Falls back to MemoryStateDB if no persistent block DB is available.
	//
	// IMPORTANT: NewBlockchain is called BEFORE ts.Commit() so that the
	// Blockchain can snapshot ts.mem (which still holds genesis accounts) into
	// execGenesisState. After Commit(), ts.mem is reset to empty and the
	// snapshot would be empty as well.
	var statedb state.StateDB
	var genesisTrieStateDB *state.TrieStateDB
	if n.db != nil {
		stateBackend := rawdb.NewMemoryDB()
		ts := state.NewTrieStateDBFromMemoryWithGCMode(stateBackend, memStatedb, config.GCMode)
		genesisTrieStateDB = ts
		statedb = ts
	} else {
		statedb = memStatedb
	}

	bc, err := chain.NewBlockchain(chainConfig, genesis, statedb, n.db, chain.BlockchainOpts{
		Dependency8288Runner: n.dependency8288Runner,
		PQ8288Runner:         n.pq8288Runner,
		BlockCacheSize:       config.CacheBlockSize,
		ReceiptCacheSize:     config.CacheReceiptSize,
		StateCacheSize:       config.CacheStateSize,
	})
	if err != nil {
		return nil, fmt.Errorf("init blockchain: %w", err)
	}

	// Now commit genesis state to db (after NewBlockchain has snapshotted the
	// genesis accounts into execGenesisState).
	if genesisTrieStateDB != nil {
		if _, err := genesisTrieStateDB.Commit(); err != nil {
			return nil, fmt.Errorf("commit genesis state: %w", err)
		}
	}
	if err := bc.RestoreSnapPivot(); err != nil {
		return nil, fmt.Errorf("restore snap pivot: %w", err)
	}
	n.blockchain = bc
	if err := writePersistedChainConfig(n.db, chainConfig); err != nil {
		return nil, err
	}
	if err := n.initNativeConsensus(); err != nil {
		return nil, fmt.Errorf("init native consensus: %w", err)
	}

	// Wire the ancient store (freezer) for finalized block cold storage.
	// Only opened when a persistent data directory is configured, because the
	// freezer writes append-only flat files that require a real filesystem.
	// The experimental overlay restores state from live block bodies on startup.
	if config.DataDir != "" && (chainConfig == nil || chainConfig.BinaryOverlayTime == nil) {
		as, err := rawdb.NewAncientStore(rawdb.AncientStoreConfig{
			DataDir: config.ResolvePath("ancient"),
		})
		if err != nil {
			slog.Warn("ancient store unavailable, finalized blocks stay in live DB", "err", err)
		} else {
			bc.SetAncientStore(as)
		}
	}

	// Initialize gas oracle for EIP-1559-aware gas price suggestions.
	n.gasOracle = gasrpc.NewGasOracle(gasrpc.DefaultGasOracleConfig())

	// Initialize encrypted mempool (commit-reveal MEV protection, Hegotá).
	n.encryptedProtocol = encrypted.NewEncryptedMempoolProtocol(encrypted.EncryptedProtocolConfig{
		CommitWindowBlocks: 2,
		RevealWindowBlocks: 2,
		MaxPendingCommits:  4096,
		MinRevealers:       1,
	})
	n.encryptedPool = encrypted.NewEncryptedPool()

	// Initialize per-account nonce/balance trackers for the tx pool.
	n.acctTracker = tracking.NewAcctTrack(statedb)
	n.nonceTracker = tracking.NewNonceTracker(tracking.DefaultNonceTrackerConfig(), statedb)

	// Initialize MEV protection (sandwich/frontrun detection + fair ordering).
	n.mevConfig = mevpkg.DefaultMEVProtectionConfig()

	// Initialize VOPS partial executor (I+ validity-only partial statelessness).
	n.vopsExecutor = vops.NewPartialExecutor(vops.DefaultVOPSConfig())

	// Initialize DAS network manager and DA validator (PeerDAS, EIP-7594).
	n.dasNetMgr = dasnetwork.NewDASNetworkManager(
		dasnetwork.DefaultNetworkConfig(),
		&stubCustodyManager{},
	)
	n.dasValidator = dasvalidator.NewDAValidator(dasvalidator.DefaultDAValidatorConfig())

	// Initialize teragas L2 blob scheduler (L2 1 GByte/sec north star).
	n.teragasScheduler = teragas.NewTeragasScheduler(teragas.DefaultSchedulerConfig())

	// Initialize VDF consensus for slot-based randomness (L+ secret proposers).
	n.vdfConsensus = vdf.NewVDFConsensus(vdf.DefaultVDFConsensusConfig())

	// Initialize chain inserter with verification metrics (sync/inserter).
	n.chainInserter = syncinserter.NewChainInserter(
		syncinserter.DefaultChainInserterConfig(),
		n.blockchain,
	)

	// Initialize sync support: checkpoint store, syncer, progress tracker, pipeline.
	n.checkpointStore = synccheckpoint.NewCheckpointStore(synccheckpoint.DefaultCheckpointStoreConfig())
	n.checkpointSyncer = syncchecksync.NewCheckpointSyncer(syncchecksync.DefaultCheckpointConfig())
	n.syncProgressTrack = syncsupport.NewProgressTracker()
	n.syncPipeline = syncsupport.NewSyncPipeline(syncsupport.DefaultPipelineConfig())
	n.rangeProver = syncrangeproof.NewRangeProver()
	n.beamSync = syncbeam.NewBeamSync(&stubBeamFetcher{})

	// Initialize light client (header sync + proof verification).
	n.lightClient = light.NewLightClient()

	// Initialize DAS sparse blob pool (custody-based pruning, EIP-4844/7594).
	n.dasBlobPool = dasblobpool.NewSparseBlobPool(4) // 4 subnets default

	// Initialize transaction pool.
	poolCfg := txpool.DefaultConfig()
	// BB-2.2: propagate experimental LocalTx flag into pool config.
	poolCfg.AllowLocalTx = config.ExperimentalLocalTx
	poolCfg.ExperimentalFramePaymasterV1 = config.ExperimentalFramePaymasterV1
	poolCfg.ExperimentalFramePaymaster12041 = config.ExperimentalFramePaymaster12041
	// EIP-7701: propagate AA tx acceptance flag into pool config (--txpool.allow-aa).
	poolCfg.AllowAATx = config.AllowAATx
	// EIP-2780: tell the pool whether the chain runs Glamsterdan so it uses
	// the correct (lower) base intrinsic gas for validation.
	// Seed the block gas limit from the restored head; SetForkRules and Reset
	// below install its complete admission context before journal replay.
	if head := bc.CurrentBlock(); head != nil {
		poolCfg.BlockGasLimit = head.GasLimit()
	}
	// --txpool.price-history: number of blocks for the gas-price suggestor.
	if config.TxpoolPriceHistory > 0 {
		poolCfg.PriceHistoryBlocks = config.TxpoolPriceHistory
	}
	n.txPool = txpool.New(poolCfg, bc.State())
	if bc.Config() != nil {
		n.txPool.SetForkRules(bc.Config(), bc.CurrentBlock().Time())
	}
	n.txPool.Reset(bc.State(), bc.CurrentBlock().Header())
	n.txPool.RecordBlock(bc.CurrentBlock().Header(), bc.CurrentBlock().Transactions())
	if chainConfig.IsPublic8288() {
		n.txPool.ConfigurePublic8288(n.dependency8288Runner)
	}
	if err := n.initDependency8288Journal(); err != nil {
		return nil, err
	}

	// Initialize tx journal for pending tx persistence across restarts.
	// Journal replay must happen after n.txPool is initialized.
	journalPath := config.ResolvePath("transactions.rlp")
	if j, jerr := txjournal.NewTxJournal(journalPath); jerr != nil {
		slog.Warn("tx journal init failed", "path", journalPath, "err", jerr)
	} else {
		n.txJournal = j
		// Replay previously journaled txs into the pool (crash recovery).
		if journaledTxs, _, loadErr := txjournal.Load(journalPath); loadErr == nil {
			for _, tx := range journaledTxs {
				_ = n.txPool.AddLocal(tx) // best-effort replay; ignore errors
			}
			slog.Info("tx journal replayed", "count", len(journaledTxs))
		}
	}

	// Initialize EP-3 STARK mempool gossip subsystem.
	n.topicMgr = p2p.NewTopicManager(p2p.DefaultTopicParams())
	broadcaster := p2p.NewMempoolBroadcaster(n.topicMgr)
	n.starkAgg = txpool.NewSTARKAggregator("eth2030-node")
	n.starkAgg.SetBroadcaster(broadcaster)
	// Subscribe to incoming STARK ticks from peers.
	if err := n.topicMgr.Subscribe(p2p.STARKMempoolTick, func(_ p2p.GossipTopic, _ p2p.MessageID, data []byte) {
		var tick txpool.MempoolAggregationTick
		if err := tick.UnmarshalBinary(data); err != nil {
			slog.Debug("stark tick decode error", "err", err)
			return
		}
		slot := n.currentSlot.Load()
		if err := n.starkAgg.MergeTickAtSlot(&tick, slot); err != nil {
			slog.Debug("stark tick merge error", "err", err)
		}
	}); err != nil {
		slog.Warn("stark mempool tick subscribe failed", "err", err)
	}

	// The selected Heze bridge requires authenticated beacon context. An EL
	// without a configured consensus source cannot accept unsigned/unverified
	// IL gossip. Older focil helpers remain local research APIs only.
	n.focilILs = focil.NewILStore()
	n.focilGossip = focil.NewGossipValidator(n.focilILs, &focil.GossipContext{
		CurrentSlot: func() uint64 { return n.currentSlot.Load() },
	})
	n.hezeLists = heze.NewStore()
	if err := n.topicMgr.Subscribe(p2p.InclusionList, func(_ p2p.GossipTopic, _ p2p.MessageID, data []byte) {
		if err := n.HandleHezeInclusionList(data); err != nil {
			slog.Debug("inclusion list gossip rejected", "err", err)
			return
		}
	}); err != nil {
		slog.Warn("inclusion list gossip subscribe failed", "err", err)
	}

	// EP-3 US-PQ-6: compile AA proof circuit on startup (non-fatal; logs result).
	n.background.Add(1)
	go func() {
		defer n.background.Done()
		// Check for shutdown before expensive compile operation.
		select {
		case <-n.stop:
			return
		default:
		}

		circuit, err := proofs.CompileAACircuitGnark()
		if err != nil {
			slog.Warn("AA circuit compile failed", "err", err)
			return
		}

		// Check for shutdown before key setup.
		select {
		case <-n.stop:
			return
		default:
		}

		_, err = proofs.SetupGnarkAAKeys(circuit)
		if err != nil {
			slog.Warn("AA circuit key setup failed", "err", err)
			return
		}
		slog.Info("AA proof circuit ready", "constraints", circuit.ConstraintCount())
	}()

	// Log EP-3 configuration.
	slog.Info("EP-3 post-quantum config",
		"lean_chain", config.LeanAvailableChainMode,
		"lean_validators", config.LeanAvailableChainValidators,
		"stark_frames", config.StarkValidationFrames,
	)

	// Initialize snapshot tree (disk + diff layers) for snap-sync serving.
	// Must be done before P2P server init since snapHandler.Protocol() is
	// referenced in the Protocols slice below.
	var genesisRoot types.Hash
	if genesis := bc.Genesis(); genesis != nil {
		genesisRoot = genesis.Header().Root
	}
	if snapDB, ok := n.db.(snapshot.SnapshotDB); ok {
		n.snapshotTree = snapshot.NewTree(snapDB, genesisRoot)
		n.snapHandler = p2psnap.NewServerHandler(newSnapStateBackend(bc, n.db))
	} else {
		n.snapHandler = p2psnap.NewServerHandler(newSnapStateBackend(bc, n.db))
	}

	// Initialize negotiated ETH/68-71 block and transaction exchange.
	n.ethHandler = eth.NewHandler(bc, n.txPool, config.NetworkID)
	n.ethHandler.SetForkchoiceControlled(true)
	n.ethHandler.EnableDependencyProtocol8504(bc.Config().EIP8504Time != nil)
	n.ethHandler.EnablePQ8288Protocol(bc.Config().IsPQ8288(bc.Genesis().Time()))
	n.ethHandler.EnableDependency8288BlockProtocol(!chainConfig.IsPublic8288() && bc.Config().IsDependency8288(bc.Genesis().Time()))

	// Reset the tx pool after P2P block insertion to evict confirmed txs.
	n.ethHandler.SetOnBlockInserted(func() {
		n.ethHandler.NotifyBlockRange()
		n.txPool.SetForkRules(n.blockchain.Config(), n.blockchain.CurrentBlock().Time())
		n.txPool.Reset(n.blockchain.State(), n.blockchain.CurrentBlock().Header())
	})

	// Initialize P2P server with bootnodes, discovery port, and NAT.
	// Register the ETH protocol so peers can exchange blocks and transactions.
	nodeKey, err := loadNodeKey(config.ResolvePath("nodekey"))
	if err != nil {
		return nil, fmt.Errorf("node identity: %w", err)
	}
	p2pCfg := p2p.Config{
		EnableRLPx:        true,
		RLPxPrivateKey:    nodeKey,
		ListenAddr:        config.P2PAddr(),
		MaxPeers:          config.MaxPeers,
		BootstrapNodes:    config.Bootnodes,
		DiscoveryPort:     config.EffectiveDiscoveryPort(),
		DiscoveryV4:       config.DiscoveryV4,
		DiscoveryV5:       config.DiscoveryV5,
		DiscoveryDatabase: config.ResolvePath("discovery"),
		NAT:               config.NAT,
		Protocols:         append(n.ethHandler.Protocols(), n.snapHandler.Protocols()...),
	}
	if n.nativeConsensus != nil {
		p2pCfg.Protocols = append(p2pCfg.Protocols, n.nativeProtocol())
	}
	if chainConfig.IsPublic8288() && n.dependency8288Runner.IsPublic() {
		network := &publicNetwork{node: n, peers: make(map[string]*publicPeer)}
		n.ethHandler.SetPublicProofFetch(network.fetch)
		p2pCfg.Protocols = append(p2pCfg.Protocols, network.protocol())
	}
	if n.dependency8288Runner != nil && !chainConfig.IsPublic8288() {
		n.mode5Network = &mode5Network{node: n, peers: make(map[string]*mode5Peer)}
		p2pCfg.Protocols = append(p2pCfg.Protocols, n.mode5Protocol())
	}
	// Resolve external IP from --nat=extip:<ip> so NodeInfo enode is reachable.
	if strings.HasPrefix(config.NAT, "extip:") {
		if ip := net.ParseIP(strings.TrimPrefix(config.NAT, "extip:")); ip != nil {
			p2pCfg.ExternalIP = ip
		}
	}
	n.p2pServer = p2p.NewServer(p2pCfg)

	// EP-6 BB-1.1/1.2/1.3: initialize anonymous transport manager.
	// Parse --mixnet mode; default to simulated when unset.
	tmCfg := p2p.DefaultTransportConfig()
	if mode, err := p2p.ParseMixnetMode(config.MixnetMode); err == nil {
		tmCfg.Mode = mode
	}
	// Use the node's own RPC endpoint for transaction forwarding via external transports.
	tmCfg.RPCEndpoint = fmt.Sprintf("http://%s", config.RPCAddr())
	n.transportMgr = p2p.NewTransportManagerWithConfig(tmCfg)

	// Select the best available transport and register it.
	// When user requested a specific mode, honour it directly without probing.
	// When mode is simulated (default), probe Tor then Nym before falling back.
	var selectedTransport p2p.AnonymousTransport
	switch tmCfg.Mode {
	case p2p.ModeTorSocks5:
		selectedTransport = p2p.NewTorTransport(&p2p.TorConfig{
			ProxyAddr:   tmCfg.TorProxyAddr,
			RPCEndpoint: tmCfg.RPCEndpoint,
			DialTimeout: tmCfg.DialTimeout,
			MaxPending:  256,
		})
		slog.Info("anonymous transport: tor", "proxy", tmCfg.TorProxyAddr)
	case p2p.ModeNymSocks5:
		selectedTransport = p2p.NewNymTransport(&p2p.NymConfig{
			ProxyAddr:   tmCfg.NymProxyAddr,
			RPCEndpoint: tmCfg.RPCEndpoint,
			DialTimeout: tmCfg.DialTimeout,
			MaxPending:  256,
		})
		slog.Info("anonymous transport: nym", "proxy", tmCfg.NymProxyAddr)
	default:
		// Auto-probe: Tor → Nym → simulated.
		n.transportMgr.SelectBestTransport()
		selectedTransport = p2p.NewMixnetTransport(nil)
	}
	if err := n.transportMgr.RegisterTransport(selectedTransport); err != nil {
		slog.Warn("transport register failed", "err", err)
	}

	// Initialize RPC server with blockchain backend.
	n.canonicalProver = canonicalproof.NewService(n.lifecycleCtx, canonicalproof.Prover{})
	rpcBackend := nodebackend.NewRPCBackend(toNodeDeps(n), n.engBackend)
	adminBackend := nodebackend.NewAdminBackend(toNodeDeps(n))
	netBackend := nodebackend.NewNetBackend(toNodeDeps(n))
	n.rpcHandler = rpc.NewServer(rpcBackend)
	n.rpcHandler.SetAdminBackend(adminBackend)
	n.rpcHandler.SetNetBackend(netBackend)
	// This handler backs the Engine API's non-engine_ fallback (JWT-gated on
	// 8551); scope it to the public HTTP namespaces rather than --ws.api.
	n.rpcHandler.SetAllowedModules(config.HTTPModules)

	// Dedicated plain handler for the WebSocket path, scoped to --ws.api so
	// WebSocket cannot serve namespaces that were not explicitly enabled.
	n.wsRPCServer = rpc.NewServer(rpcBackend)
	n.wsRPCServer.SetAdminBackend(adminBackend)
	n.wsRPCServer.SetNetBackend(netBackend)
	n.wsRPCServer.SetAllowedModules(config.WSModules)
	n.rpcServer = rpc.NewExtServer(rpcBackend, rpc.ServerConfig{
		MaxRequestSize:   config.RPCMaxRequestSize,
		ReadTimeout:      30 * time.Second,
		WriteTimeout:     30 * time.Second,
		IdleTimeout:      120 * time.Second,
		ShutdownTimeout:  10 * time.Second,
		CORSAllowOrigins: config.RPCCORSAllowedOrigins(),
		AuthSecret:       config.RPCAuthSecret,
		RateLimitPerSec:  config.RPCRateLimitPerSec,
		MaxBatchSize:     config.RPCMaxBatchSize,
		AllowedModules:   config.HTTPModules,
		AllowedVhosts:    config.HTTPVhosts,
	})
	n.rpcServer.SetAdminBackend(adminBackend)
	n.rpcServer.SetNetBackend(netBackend)

	// Wire per-client/per-method rate limiter into the ExtServer middleware chain.
	// When RPCRateLimitPerSec == 0, rate limiting is disabled entirely.
	rpcRateCfg := rpcmiddleware.DefaultRPCRateLimitConfig()
	if config.RPCRateLimitPerSec > 0 {
		rpcRateCfg.PerClientRPS = config.RPCRateLimitPerSec
		rpcRateCfg.GlobalRPS = config.RPCRateLimitPerSec * 10
		rpcRateCfg.PerMethodRPS = config.RPCRateLimitPerSec / 2
	} else {
		// 0 means unlimited: set all limits to 0 so the token bucket uses
		// the "always allow" sentinel path.
		rpcRateCfg.GlobalRPS = 0
		rpcRateCfg.PerClientRPS = 0
		rpcRateCfg.PerMethodRPS = 0
	}
	n.rpcRateLimiter = rpcmiddleware.NewRPCRateLimiter(rpcRateCfg)
	n.rpcServer.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			clientIP := r.RemoteAddr
			if idx := strings.LastIndex(clientIP, ":"); idx >= 0 {
				clientIP = clientIP[:idx]
			}
			if !n.rpcRateLimiter.Allow(clientIP, r.URL.Path) {
				http.Error(w, "rate limited", http.StatusTooManyRequests)
				return
			}
			next.ServeHTTP(w, r)
		})
	})

	// Initialize gigagas gas-rate tracker (M+ 1 Ggas/sec north star).
	n.gasRateTracker = gigagas.NewGasRateTracker(100)

	// Initialize ePBS sub-systems (EIP-7732): auction, bid scoring, builder market,
	// commitment chain, bid escrow, MEV burn tracker, and slashing engine.
	if bsc, bscErr := epbsbid.NewBidScoreCalculator(epbsbid.DefaultBidScoreConfig()); bscErr == nil {
		n.epbsBid = bsc
	} else {
		slog.Warn("epbs bid scorer init failed", "err", bscErr)
	}
	n.epbsBuilder = epbsbuilder.NewBuilderMarket(epbsbuilder.DefaultBuilderMarketConfig())
	n.epbsCommit = epbscommit.NewCommitmentChain()
	n.epbsEscrow = epbsescrow.NewBidEscrow(1024)
	n.epbsMEVBurn = epbsmevburn.NewMEVBurnTracker(epbsmevburn.DefaultMEVBurnConfig())
	n.epbsSlashing = epbsslash.NewSlashingEngine(epbsslash.DefaultPenaltyMultipliers(), 100)

	// Wire state processor with paymaster slasher (AA-1.3 ePBS slashing integration).
	n.stateProcessor = execpkg.NewStateProcessor(chainConfig)
	n.stateProcessor.SetSlasher(&slashingEngineAdapter{eng: n.epbsSlashing})

	// Initialize engine payload chunker (128 KB segments for streaming to CL).
	n.payloadChunker = enginechunking.NewPayloadChunker(128 * 1024)

	// Initialize MPT→BinaryTrie incremental migrator (EIP-7864).
	// Pass ChainConfig so BinaryTrieHashFuncAt selects sha256/blake3 per fork.
	migCfg := migrate.DefaultMigrationConfig()
	migCfg.ChainConfig = chainConfig
	n.trieMigrator = migrate.NewIncrementalMigrator(mpt.New(), migCfg)

	// Initialize Portal network: content DB + DHT router (history/state content).
	var portalNodeID p2pportal.NodeID // zero node ID until real discovery is wired
	n.portalDB = p2pportal.NewContentDB(p2pportal.DefaultContentDBConfig(portalNodeID))
	var portalSelfID [32]byte // zero self-ID for now
	portalKT := discover.NewKademliaTable(portalSelfID, discover.DefaultKademliaConfig())
	n.portalRouter = p2pportal.NewDHTRouter(portalKT, p2pportal.DefaultDHTRouterConfig())

	// Initialize standalone DiscV5 Kademlia DHT (p2p/discv5).
	// Uses a zero self-ID derived from the portal node ID slot; a no-op
	// Transport is passed so Ping/FindNode are harmless until a real UDP
	// transport is wired. Explicit UDP discovery is owned by the P2P server and
	// uses the persisted RLPx identity, not this research helper.
	var discSelfID discv5.NodeID
	copy(discSelfID[:], portalSelfID[:])
	n.discV5 = discv5.New(discSelfID, discv5.Config{}, nil)

	// Seed DiscV5 routing table with configured bootnodes.
	for _, bn := range strings.Split(config.Bootnodes, ",") {
		bn = strings.TrimSpace(bn)
		if bn == "" {
			continue
		}
		if rec := bootnodeToDiscV5Record(bn); rec != nil {
			_ = n.discV5.AddNode(rec)
		}
	}

	// Initialize beacon syncer and blob sync manager.
	n.executionSync = syncbeacon.NewExecutionSyncer(bc, n.ethHandler, n.applyExecutionTarget, config.DataDir)
	if config.SyncMode == "snap" {
		n.executionSync.SetPivotSync(n.syncFinalizedPivot)
	}
	n.blobSyncMgr = syncbeacon.NewBlobSyncManager(syncbeacon.DefaultBlobSyncConfig())

	// Initialize P2P sub-systems: NAT traversal, message dispatch, nonce
	// announcer (EIP-8077), and request/response framing.
	natCfg := p2pnat.NATManagerConfig{
		MappingLifetime: 20 * time.Minute,
		RenewInterval:   10 * time.Minute,
	}
	// Propagate extip:<ip> from --nat into the NAT manager so ExternalIP() works
	// without doing gateway discovery.
	if strings.HasPrefix(config.NAT, "extip:") {
		if ip := net.ParseIP(strings.TrimPrefix(config.NAT, "extip:")); ip != nil {
			natCfg.ManualExternalIP = ip
		}
	}
	n.natMgr = p2pnat.NewNATManager(natCfg)
	n.p2pDispatch = p2pdispatch.NewMessageRouter(p2pdispatch.RouterConfig{})
	n.nonceAnnouncer = p2pnonce.NewNonceAnnouncer()
	rrProto := p2preqresp.NewReqRespProtocol(p2preqresp.DefaultProtocolConfig())
	n.reqRespMgr = p2preqresp.NewReqRespManager(rrProto, p2preqresp.DefaultRetryConfig())

	// Initialize shared mempool abstraction (MineableSet interface).
	n.sharedPool = shared.NewSharedMempool(shared.DefaultSharedMempoolConfig())

	// Initialize engine EL-side builder auction.
	n.engineAuction = engineauction.NewBuilderAuction(engineauction.DefaultAuctionConfig())

	// Initialize trie sub-systems: state pruner (bloom-filter reachability),
	// stack-trie node collector (snap-sync trie building), and binary-trie
	// announcement set (EIP-8077 trie proof gossip).
	if fdb, ok := n.db.(*rawdb.FileDB); ok {
		n.statePruner = trieprunestate.NewPruner(
			trieprunestate.PrunerConfig{BloomSize: trieprunestate.DefaultBloomSize},
			fdb,
		)
	}
	n.triePruner = trieprune.NewStatePruner(128) // keep 128 recent state roots
	n.stackTrie = triestack.NewStackTrieNodeCollector()
	n.trieAnnouncer = trieannounce.NewAnnounceBinaryTrie()

	// Initialize RPC method registry for dynamic method routing and capability
	// advertisement.  Register the core eth_ methods so HasMethod / Methods()
	// return accurate results; the real dispatch still goes through ExtServer.
	n.rpcRegistry = rpcregistry.NewMethodRegistry()
	if err := n.rpcRegistry.RegisterBatch([]rpcregistry.MethodInfo{
		{Name: "eth_blockNumber", Namespace: "eth", Description: "Returns current block number", ParamCount: 0,
			Handler: func(params []interface{}) (interface{}, error) { return "0x0", nil }},
		{Name: "eth_getBalance", Namespace: "eth", Description: "Returns account balance", ParamCount: 2,
			Handler: func(params []interface{}) (interface{}, error) { return "0x0", nil }},
		{Name: "eth_sendRawTransaction", Namespace: "eth", Description: "Submits signed transaction", ParamCount: 1,
			Handler: func(params []interface{}) (interface{}, error) { return types.Hash{}.Hex(), nil }},
		{Name: "eth_getTransactionCount", Namespace: "eth", Description: "Returns account nonce", ParamCount: 2,
			Handler: func(params []interface{}) (interface{}, error) { return "0x0", nil }},
		{Name: "eth_gasPrice", Namespace: "eth", Description: "Returns current gas price", ParamCount: 0,
			Handler: func(params []interface{}) (interface{}, error) { return "0x1", nil }},
		{Name: "eth_feeHistory", Namespace: "eth", Description: "Returns fee history", ParamCount: 3,
			Handler: func(params []interface{}) (interface{}, error) { return nil, nil }},
		{Name: "eth_getBlockByNumber", Namespace: "eth", Description: "Returns block by number", ParamCount: 2,
			Handler: func(params []interface{}) (interface{}, error) { return nil, nil }},
		{Name: "eth_getTransactionReceipt", Namespace: "eth", Description: "Returns tx receipt", ParamCount: 1,
			Handler: func(params []interface{}) (interface{}, error) { return nil, nil }},
	}); err != nil {
		slog.Warn("rpc registry batch register", "err", err)
	}

	// Initialize native rollup sub-systems (EIP-8079): anchor contract, L1↔L2
	// bridge, proof generator, rollup registry, and sequencer.
	n.rollupAnchor = rollupanchor.NewContract()
	n.rollupBridge = rollupbridge.NewBridge(rollupbridge.DefaultConfig())
	n.rollupProof = rollupproof.NewMessageProofGenerator()
	n.rollupRegistry = rollupregistry.NewRegistry()
	// Register the default L1 execution chain as native rollup ID 1 (EIP-8079).
	if _, rrErr := n.rollupRegistry.RegisterRollup(rollupregistry.RollupConfig{
		ID:       1,
		Name:     "eth2030-l1",
		GasLimit: 30_000_000,
	}); rrErr != nil {
		slog.Warn("rollup registry: register L1 chain", "err", rrErr)
	}
	n.rollupSeq = rollupseq.NewSequencer(rollupseq.DefaultConfig())

	// Initialize forkchoice state manager (reorg detection + proposer boost).
	// Seed with genesis so initial head is the genesis block.
	genesisInfo := &forkchoice.BlockInfo{
		Hash:       genesis.Hash(),
		ParentHash: genesis.Header().ParentHash,
		Number:     genesis.NumberU64(),
		Slot:       genesis.NumberU64(),
	}
	n.fcStateManager = forkchoice.NewForkchoiceStateManagerWithBuffer(genesisInfo, uint64(config.CacheFCPruneBuffer))
	n.fcStateManager.SetChain(bc)
	n.fcTracker = forkchoice.NewForkchoiceTrackerWithCaps(config.CacheFCHistory, config.CacheFCReorgHistory, config.CacheAllocatedIDs)

	// Register reorg listeners: log the event, reset txpool trackers, and
	// clear the ePBS escrow for the orphaned slot.
	n.fcStateManager.OnReorg(func(ev forkchoice.ReorgEvent) {
		slog.Warn("chain reorg detected",
			"slot", ev.Slot,
			"oldHead", ev.OldHead,
			"newHead", ev.NewHead,
			"depth", ev.Depth,
			"oldNum", ev.OldHeadNumber,
			"newNum", ev.NewHeadNumber,
		)
	})
	n.fcStateManager.OnReorg(func(ev forkchoice.ReorgEvent) {
		// Reset tx pool state views so pending/queued reflect the new chain tip.
		if n.txPool != nil && n.blockchain != nil {
			n.txPool.SetForkRules(n.blockchain.Config(), n.blockchain.CurrentBlock().Time())
			n.txPool.Reset(n.blockchain.State(), n.blockchain.CurrentBlock().Header())
		}
	})
	n.fcStateManager.OnReorg(func(ev forkchoice.ReorgEvent) {
		// Prune ePBS escrow entries for the reorged-out slot.
		if n.epbsEscrow != nil && ev.OldHeadNumber > 0 {
			n.epbsEscrow.PruneBefore(ev.OldHeadNumber)
		}
	})

	// Initialize Engine API server.
	n.engBackend = nodebackend.NewEngineBackend(toNodeDeps(n))
	n.engineServer = engine.NewEngineAPI(n.engBackend)
	if config.EngineTimeout > 0 {
		n.engineServer.SetRequestTimeout(config.EngineTimeout)
	}
	// Builder registration, collateral and signed bids belong to the CL's
	// EIP-7732 registry; deposits/exits use the canonical EIP-8282 requests.
	// Forward eth_/web3_/net_/admin_ methods on the engine port to the RPC handler.
	n.engineServer.SetEthHandler(n.rpcHandler.Handler())
	n.engineServer.SetAuthVhosts(config.AuthVhosts)
	n.engineServer.SetMaxRequestSize(config.EngineMaxRequestSize)
	if token, err := resolveEngineAuthToken(config); err != nil {
		return nil, fmt.Errorf("engine auth: %w", err)
	} else if token != "" {
		n.engineServer.SetAuthSecret(token)
	} else {
		data, err := os.ReadFile(config.JWTSecretPath())
		if err != nil {
			return nil, fmt.Errorf("engine JWT secret: %w", err)
		}
		secret, err := hex.DecodeString(strings.TrimPrefix(strings.TrimSpace(string(data)), "0x"))
		if err != nil || len(secret) != 32 {
			return nil, errors.New("engine JWT secret must be 32 hex-encoded bytes")
		}
		n.engineServer.SetJWTSecret([32]byte(secret))
	}

	initialized = true
	return n, nil
}

// Start reserves required endpoints, starts owned subsystems, and publishes
// readiness only after all fallible startup steps have succeeded. Failure is
// terminal for this instance; New can immediately reuse the released datadir.
func (n *Node) Start() (startErr error) {
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.closed {
		return ErrNodeStopped
	}
	if n.running {
		return errors.New("node already running")
	}
	defer func() {
		if startErr != nil {
			startErr = errors.Join(startErr, n.stopLocked())
		}
	}()
	bind := func(role, address string) (net.Listener, error) {
		ln, err := net.Listen("tcp", address)
		if err != nil {
			return nil, fmt.Errorf("bind %s: %w", role, err)
		}
		n.listeners = append(n.listeners, ln)
		return ln, nil
	}
	rpcLn, err := bind("rpc", n.config.RPCAddr())
	if err != nil {
		return err
	}
	engineLn, err := bind("engine", n.config.AuthListenAddr())
	if err != nil {
		return err
	}
	var wsLn, metricsLn net.Listener
	if n.config.WSEnabled {
		wsLn, err = bind("ws", n.config.WSListenAddr())
		if err != nil {
			return err
		}
	}
	if n.config.Metrics {
		metricsLn, err = bind("metrics", n.config.MetricsListenAddr())
		if err != nil {
			return err
		}
	}

	if n.dasNetMgr != nil {
		n.dasNetMgr.Start()
	}
	if n.lightClient != nil {
		if err := n.lightClient.Start(); err != nil {
			return fmt.Errorf("start light client: %w", err)
		}
	}
	if n.starkAgg != nil {
		if err := n.starkAgg.Start(); err != nil {
			return fmt.Errorf("start stark aggregator: %w", err)
		}
	}
	if n.transportMgr != nil {
		if errs := n.transportMgr.StartAll(); len(errs) > 0 {
			return fmt.Errorf("start transports: %w", errors.Join(errs...))
		}
	}
	if err := n.p2pServer.Start(); err != nil {
		return fmt.Errorf("start p2p: %w", err)
	}
	if n.natMgr != nil {
		if err := n.natMgr.Start(); err != nil {
			return fmt.Errorf("start NAT: %w", err)
		}
	}
	// Start each worker once, after required socket reservations succeed.
	n.executionSync.Start()
	if n.dependency8288Runner.IsPublic() {
		n.background.Add(1)
		go func() { defer n.background.Done(); n.txPool.RunPublic8288(n.lifecycleCtx) }()
	}
	if n.mode5Network != nil {
		n.background.Add(1)
		go func() { defer n.background.Done(); n.mode5Network.run(n.lifecycleCtx) }()
	}
	if n.nativeConsensus != nil {
		n.nativeConsensus.Start()
	}
	n.startSnapHistory()
	if n.config.DNSDiscovery != "" {
		n.background.Add(1)
		go func() { defer n.background.Done(); n.runDNSDiscovery(n.config.DNSDiscovery) }()
	}
	n.discV5.Start()
	n.background.Add(1)
	go func() { defer n.background.Done(); n.runDiscV5PeerFeed() }()

	if err := n.rpcServer.ServeListener(rpcLn); err != nil {
		return fmt.Errorf("start rpc: %w", err)
	}
	if err := n.engineServer.ServeListener(engineLn); err != nil {
		return fmt.Errorf("start engine: %w", err)
	}
	serveHTTP := func(role string, srv *http.Server, ln net.Listener) {
		n.background.Add(1)
		go func() {
			defer n.background.Done()
			if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) && !errors.Is(err, net.ErrClosed) {
				slog.Error(role+" server error", "err", err)
			}
		}()
	}
	if wsLn != nil {
		// WS dispatch goes through the WS-scoped handler (--ws.api allowlist),
		// not the engine-fallback handler.
		n.wsServer = newWSServer(n.wsRPCServer.Handler(), wsLn.Addr().String(), n.config.WSOrigins)
		serveHTTP("WebSocket", n.wsServer, wsLn)
	}
	if metricsLn != nil {
		mux := http.NewServeMux()
		mux.Handle("/debug/pprof/goroutine", pprof.Handler("goroutine"))
		mux.Handle("/debug/vars", expvar.Handler())
		pe := metrics.NewPrometheusExporter(metrics.DefaultRegistry, metrics.DefaultPrometheusConfig())
		mux.Handle("/metrics", pe.Handler())
		n.metricsServer = &http.Server{Addr: metricsLn.Addr().String(), Handler: mux}
		serveHTTP("Metrics", n.metricsServer, metricsLn)
	}
	n.running = true
	slog.Info("node started successfully", "p2p", n.p2pServer.ListenAddr(), "rpc", n.rpcServer.Addr(), "engine", n.engineServer.Addr())
	return nil
}

// Stop releases every initialized owner, including nodes never successfully
// started. It is idempotent and always unblocks Wait, even after partial New.
func (n *Node) Stop() error {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.stopLocked()
}

func (n *Node) stopLocked() error {
	if n.closed {
		return nil
	}
	n.closed = true
	n.running = false
	if n.lifecycleCancel != nil {
		n.lifecycleCancel()
	}
	if n.canonicalProver != nil {
		n.canonicalProver.Close()
	}
	if n.pq8288Runner != nil {
		n.pq8288Runner.Close()
	}
	if n.dependency8288Runner != nil {
		n.dependency8288Runner.Close()
	}
	if n.stop != nil {
		close(n.stop)
	}
	var failures []error
	record := func(role string, err error) {
		if err != nil {
			failures = append(failures, fmt.Errorf("stop %s: %w", role, err))
		}
	}
	if n.historyCancel != nil {
		n.historyCancel()
		<-n.historyDone
		n.historyCancel = nil
	}
	if n.executionSync != nil {
		n.executionSync.Stop()
	}
	if n.nativeConsensus != nil {
		n.nativeConsensus.Stop()
	}
	if n.dasNetMgr != nil {
		n.dasNetMgr.Stop()
	}
	if n.lightClient != nil {
		n.lightClient.Stop()
	}
	if n.teragasScheduler != nil {
		n.teragasScheduler.Stop()
	}
	if n.starkAgg != nil {
		n.starkAgg.Stop()
	}
	if n.transportMgr != nil {
		for _, err := range n.transportMgr.StopAll() {
			record("transport", err)
		}
	}
	if n.engineServer != nil {
		record("engine", n.engineServer.Stop())
	}
	if n.rpcServer != nil {
		record("rpc", n.rpcServer.Stop())
	}
	if n.wsServer != nil {
		// Shutdown invokes the existing hijacked-connection cancellation hook.
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		err := n.wsServer.Shutdown(ctx)
		cancel()
		if err != nil {
			_ = n.wsServer.Close()
		}
		record("ws", err)
	}
	if n.metricsServer != nil {
		record("metrics", n.metricsServer.Close())
	}
	for _, ln := range n.listeners {
		_ = ln.Close()
	}
	if n.discV5 != nil {
		n.discV5.Stop()
	}
	if n.natMgr != nil {
		n.natMgr.Stop()
	}
	if n.p2pDispatch != nil {
		n.p2pDispatch.Close()
	}
	if n.reqRespMgr != nil {
		n.reqRespMgr.Close()
	}
	if n.portalDB != nil {
		n.portalDB.Close()
	}
	if n.p2pServer != nil {
		n.p2pServer.Stop()
	}
	n.background.Wait()
	if n.txPool != nil {
		record("mode5 wrapper journal", n.txPool.FlushDependency8288())
	}
	if n.engBackend != nil {
		n.engBackend.Close()
	}
	if n.blockchain != nil {
		if store := n.blockchain.AncientStore(); store != nil {
			record("ancient store", store.Close())
		}
	}
	if n.db != nil {
		record("database", n.db.Close())
		n.db = nil
	}
	return errors.Join(failures...)
}

// Wait blocks until the node is stopped.
func (n *Node) Wait() {
	<-n.stop
}

// Blockchain returns the blockchain instance.
func (n *Node) Blockchain() *chain.Blockchain {
	return n.blockchain
}

// TxPool returns the transaction pool.
func (n *Node) TxPool() *txpool.TxPool {
	return n.txPool
}

// Config returns the node configuration.
func (n *Node) Config() *Config {
	return n.config
}

// Running reports whether the node is currently running.
func (n *Node) Running() bool {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.running
}

// chainConfigForNetwork returns the chain config for the given network name.
func chainConfigForNetwork(network string) *coreconfig.ChainConfig {
	switch network {
	case "mainnet":
		return coreconfig.MainnetConfig
	case "sepolia":
		return coreconfig.SepoliaConfig
	case "holesky":
		return coreconfig.HoleskyConfig
	default:
		return coreconfig.MainnetConfig
	}
}

func resolveEngineAuthToken(cfg *Config) (string, error) {
	if cfg.EngineAuthToken != "" {
		return strings.TrimSpace(cfg.EngineAuthToken), nil
	}
	if cfg.EngineAuthTokenPath == "" {
		return "", nil
	}

	data, err := os.ReadFile(cfg.EngineAuthTokenPath)
	if err != nil {
		return "", err
	}
	token := strings.TrimSpace(string(data))
	if token == "" {
		return "", fmt.Errorf("engine auth token file is empty")
	}
	return token, nil
}

// genesisForNetwork returns the genesis specification for the given network.
func genesisForNetwork(network string) *coreconfig.Genesis {
	switch network {
	case "mainnet":
		return coreconfig.DefaultGenesisBlock()
	case "sepolia":
		return coreconfig.DefaultSepoliaGenesisBlock()
	case "holesky":
		return coreconfig.DefaultHoleskyGenesisBlock()
	default:
		return coreconfig.DefaultGenesisBlock()
	}
}

// makeGenesisBlock creates a minimal genesis block.
func makeGenesisBlock() *types.Block {
	header := &types.Header{
		Root:        types.EmptyRootHash,
		TxHash:      types.EmptyRootHash,
		ReceiptHash: types.EmptyRootHash,
		Number:      big.NewInt(0),
		GasLimit:    30_000_000,
		GasUsed:     0,
		Time:        0,
		Difficulty:  new(big.Int),
		BaseFee:     big.NewInt(1_000_000_000), // 1 gwei
		UncleHash:   types.EmptyUncleHash,
	}
	return types.NewBlock(header, nil)
}

// ensureJWTSecret generates a random JWT secret and writes it to the
// configured path if JWTSecret is empty or the file does not yet exist.
// The parent directory is created if necessary.
func ensureJWTSecret(config *Config) error {
	path := config.JWTSecretPath()

	// If the file already exists, nothing to do.
	if _, err := os.Stat(path); err == nil {
		return nil
	}

	// Ensure parent directory exists.
	if err := os.MkdirAll(config.DataDir, 0700); err != nil {
		return fmt.Errorf("create datadir for jwt secret: %w", err)
	}

	// Generate 32 random bytes.
	secret := make([]byte, 32)
	if _, err := rand.Read(secret); err != nil {
		return fmt.Errorf("generate random secret: %w", err)
	}

	// Write as hex string (0x-prefixed to match geth convention).
	content := "0x" + hex.EncodeToString(secret) + "\n"
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		return fmt.Errorf("write jwt secret to %s: %w", path, err)
	}

	slog.Info("generated JWT secret", "path", path)
	return nil
}

// newWSServer owns the parent lifetime for upgraded connections as well as HTTP.
func newWSServer(handler http.Handler, address string, origins []string) *http.Server {
	ctx, cancel := context.WithCancel(context.Background())
	server := &http.Server{
		Addr:        address,
		Handler:     buildWSHandler(handler, origins),
		BaseContext: func(net.Listener) context.Context { return ctx },
	}
	// HTTP shutdown does not close hijacked WebSockets by itself.
	server.RegisterOnShutdown(cancel)
	return server
}

// buildWSHandler creates an http.Handler that accepts WebSocket upgrade
// requests and serves JSON-RPC 2.0 over the persistent connection.
// The origins list restricts which Origin headers are allowed;
// an empty list or ["*"] allows all origins.
func buildWSHandler(handler http.Handler, origins []string) http.Handler {
	allowAll := len(origins) == 0 || (len(origins) == 1 && origins[0] == "*")
	upgrader := websocket.Upgrader{
		ReadBufferSize:  4096,
		WriteBufferSize: 4096,
		CheckOrigin: func(r *http.Request) bool {
			if allowAll {
				return true
			}
			return sliceContains(origins, r.Header.Get("Origin"))
		},
	}
	httpHandler := handler
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !websocket.IsWebSocketUpgrade(r) {
			httpHandler.ServeHTTP(w, r)
			return
		}
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			slog.Debug("ws upgrade error", "err", err)
			return
		}
		serveWSConn(r.Context(), conn, handler)
	})
}

// maxPendingWSRequests bounds frames retained while the current request executes.
const maxPendingWSRequests = 16

// serveWSConn has exactly one reader and one writer. Reading continues while
// execution runs so a remote close cancels the actual request, including when
// other frames have already been queued.
func serveWSConn(parent context.Context, conn *websocket.Conn, handler http.Handler) {
	ctx, cancel := context.WithCancel(parent)
	messages := make(chan []byte, maxPendingWSRequests)
	readerDone := make(chan struct{})
	stop := func() { cancel(); _ = conn.Close() }
	defer func() { stop(); <-readerDone }()
	conn.SetReadLimit(rpc.WSMaxMessageSize)
	go func() {
		defer close(readerDone)
		defer stop()
		for {
			_, message, err := conn.ReadMessage()
			if err != nil {
				return
			}
			select {
			case messages <- message:
			default:
				_ = conn.WriteControl(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.ClosePolicyViolation, "RPC request queue limit"), time.Now().Add(50*time.Millisecond))
				return
			}
		}
	}()
	for {
		select {
		case <-ctx.Done():
			return
		case message := <-messages:
			if ctx.Err() != nil {
				return
			}
			response := dispatchWSRequest(ctx, handler, message)
			if ctx.Err() != nil {
				return
			}
			if err := conn.SetWriteDeadline(time.Now().Add(rpc.WSWriteTimeout)); err != nil {
				return
			}
			if err := conn.WriteMessage(websocket.TextMessage, response); err != nil {
				return
			}
		}
	}
}

// dispatchWSRequest carries connection lifetime through the existing HTTP RPC path.
func dispatchWSRequest(ctx context.Context, handler http.Handler, body []byte) []byte {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "/", strings.NewReader(string(body)))
	if err != nil {
		return errorResponse("parse error")
	}
	req.Header.Set("Content-Type", "application/json")
	rw := &bufResponseWriter{header: make(http.Header)}
	handler.ServeHTTP(rw, req)
	return rw.buf
}

// errorResponse returns a minimal JSON-RPC error response.
func errorResponse(msg string) []byte {
	type rpcErr struct {
		JSONRPC string `json:"jsonrpc"`
		Error   struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	r := rpcErr{JSONRPC: "2.0"}
	r.Error.Code = -32700
	r.Error.Message = msg
	b, _ := json.Marshal(r)
	return b
}

// bufResponseWriter is an in-memory http.ResponseWriter.
type bufResponseWriter struct {
	header http.Header
	buf    []byte
	status int
}

func (b *bufResponseWriter) Header() http.Header    { return b.header }
func (b *bufResponseWriter) WriteHeader(status int) { b.status = status }
func (b *bufResponseWriter) Write(p []byte) (int, error) {
	b.buf = append(b.buf, p...)
	return len(p), nil
}

// sliceContains reports whether s contains elem (case-insensitive).
func sliceContains(s []string, elem string) bool {
	lower := strings.ToLower(elem)
	for _, v := range s {
		if strings.ToLower(v) == lower {
			return true
		}
	}
	return false
}

// runDNSDiscovery resolves peers from a DNS EIP-1459 tree URL and connects
// to them via the P2P server. It runs once at startup and logs results.
type nodeDNSResolver struct{ ctx context.Context }

func (r nodeDNSResolver) LookupTXT(domain string) ([]string, error) {
	return net.DefaultResolver.LookupTXT(r.ctx, domain)
}

func (n *Node) runDNSDiscovery(treeURL string) {
	// Parse "enrtree://<pubkey>@<domain>" format.
	domain := treeURL
	if idx := strings.Index(treeURL, "@"); idx >= 0 {
		domain = treeURL[idx+1:]
	}

	client := dnsdisc.NewDNSClientWithResolver(dnsdisc.DNSConfig{Domain: domain}, nodeDNSResolver{n.lifecycleCtx})

	nodes, err := client.Resolve(domain)
	if err != nil {
		slog.Warn("DNS discovery failed", "url", treeURL, "err", err)
		return
	}

	slog.Info("DNS discovery found peers", "count", len(nodes), "domain", domain)
	for _, node := range nodes {
		addr := node.String()
		if addr == "" {
			continue
		}
		if err := n.p2pServer.AddPeer(addr); err != nil {
			slog.Debug("DNS discovery: failed to add peer", "addr", addr, "err", err)
		}
	}
}

// stubCustodyManager is a no-op CustodyManager used until a real peer custody
// backend is wired. It returns an empty peer list for every column.
type stubCustodyManager struct{}

func (s *stubCustodyManager) FindPeersForColumn(_ uint64) ([][32]byte, error) {
	return nil, nil
}

// stubBeamFetcher is a no-op BeamStateFetcher used until the P2P layer is
// wired to serve on-demand state requests during beam sync.
type stubBeamFetcher struct{}

func (s *stubBeamFetcher) FetchAccount(_ types.Address) (*syncbeam.BeamAccountData, error) {
	return nil, errors.New("beam: no network fetcher wired")
}

func (s *stubBeamFetcher) FetchStorage(_ types.Address, _ types.Hash) (types.Hash, error) {
	return types.Hash{}, errors.New("beam: no network fetcher wired")
}

// slashingEngineAdapter adapts epbsslash.SlashingEngine to the
// coreconfig.PaymasterSlasher interface used by the state processor.
type slashingEngineAdapter struct {
	eng *epbsslash.SlashingEngine
}

func (a *slashingEngineAdapter) SlashOnBadSettlement(addr types.Address) error {
	_, err := a.eng.EvaluateAll(nil, nil, addr)
	return err
}

var _ coreconfig.PaymasterSlasher = (*slashingEngineAdapter)(nil)

// bootnodeToDiscV5Record converts a bootnode address string (enode:// or bare
// host:port) into a discv5.NodeRecord for routing table seeding. Returns nil
// when the address cannot be parsed.
func bootnodeToDiscV5Record(addr string) *discv5.NodeRecord {
	// Strip "enode://<pubkey>@" prefix if present.
	hostport := addr
	if idx := strings.Index(addr, "@"); idx >= 0 {
		hostport = addr[idx+1:]
	}
	// Remove any URL scheme.
	if idx := strings.Index(hostport, "://"); idx >= 0 {
		hostport = hostport[idx+3:]
	}
	host, portStr, err := net.SplitHostPort(hostport)
	if err != nil {
		return nil
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return nil
	}
	var portNum int
	if _, err := fmt.Sscanf(portStr, "%d", &portNum); err != nil {
		return nil
	}
	if portNum == 0 {
		return nil
	}
	port := uint16(portNum)
	// Derive a stable NodeID from the IP bytes via Keccak256.
	hash := crypto.Keccak256(ip)
	var id discv5.NodeID
	copy(id[:], hash)
	return &discv5.NodeRecord{
		NodeID:  id,
		IP:      ip,
		UDPPort: port,
		TCPPort: port,
	}
}

// runDiscV5PeerFeed periodically performs a random lookup in the standalone
// DiscV5 DHT and feeds discovered peer addresses into the P2P server.
func (n *Node) runDiscV5PeerFeed() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-n.stop:
			return
		case <-ticker.C:
			peers := n.discV5.RandomLookup()
			for _, rec := range peers {
				if rec.IP == nil || rec.TCPPort == 0 {
					continue
				}
				addr := fmt.Sprintf("%s:%d", rec.IP.String(), rec.TCPPort)
				if err := n.p2pServer.AddPeer(addr); err != nil {
					slog.Debug("discv5: failed to add peer", "addr", addr, "err", err)
				}
			}
		}
	}
}
