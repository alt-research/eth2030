package node

import (
	"encoding/hex"
	"errors"
	"strings"

	"github.com/eth2030/eth2030/core/config"
	"github.com/eth2030/eth2030/core/dependency8288"
	v6 "github.com/eth2030/eth2030/core/public8288"
	"github.com/eth2030/eth2030/core/types"
)

func checkPublic8288(cfg *Config, c *config.ChainConfig, g *types.Block) error {
	if !c.IsPublic8288() {
		if cfg.Public8288PairLowCapacity || cfg.Public8288PairSocket != "" || cfg.Public8288PairDir != "" || cfg.Public8288Economic || cfg.Public8288Scheduled || cfg.Public8288FreshPipeline || cfg.Public8288Session != "" || cfg.ExperimentalPublic8288 || cfg.Public8288Package != "" || cfg.Public8288Socket != "" || cfg.Public8288Backend != "" || cfg.Public8288Region != "" || cfg.Public8288Generation != 0 {
			return errors.New("public8288 flags require the independent P0 genesis")
		}
		return nil
	}
	if cfg.Public8288PairLowCapacity || cfg.Public8288PairSocket != "" || cfg.Public8288PairDir != "" {
		if !cfg.Public8288Economic {
			return errors.New("paired preparation requires public8288.economic")
		}
		if err := dependency8288.CheckPublicPair(cfg.Public8288Backend, cfg.Public8288Socket, cfg.Public8288PairSocket, cfg.Public8288PairDir); err != nil {
			return err
		}
	}
	if cfg.Public8288FreshPipeline && cfg.Public8288Session != "pip3" {
		return errors.New("fresh pipeline control requires pip3")
	}
	if cfg.Public8288Economic && !cfg.Public8288Scheduled {
		return errors.New("public8288.economic requires scheduled selection")
	}
	if cfg.Public8288Scheduled && cfg.Public8288Session == "" {
		return errors.New("public8288.scheduled requires liv3 or pip3")
	}
	if !v6.ValidSession(cfg.Public8288Session) {
		return errors.New("unsupported public8288.session")
	}
	if !cfg.ExperimentalPublic8288 || cfg.GenesisPath == "" || cfg.DataDir == "" || string(g.Extra()) != dependency8288.PublicProfile || cfg.NetworkID != c.ChainID.Uint64() {
		return errors.New("P0 requires --experimental.public8288, persistent storage, independent genesis extraData and matching network ID")
	}
	if cfg.Dependency8288Worker != "" || cfg.Dependency8288WorkerSHA256 != "" || cfg.Dependency8288WorkerTransport != "" || cfg.Dependency8288WorkerJobs != 0 || cfg.Dependency8288ProverURL != "" || cfg.Dependency8288ProverToken != "" || cfg.Dependency8288ProverAPI != "" || cfg.Dependency8288ProverSHA256 != "" {
		return errors.New("P0 excludes SDK022 worker and prover flags")
	}
	return nil
}
func openPublic8288(cfg *Config, g *types.Block) (*dependency8288.Runner, error) {
	region, e := hex.DecodeString(strings.TrimPrefix(cfg.Public8288Region, "0x"))
	if e != nil || len(region) != 32 {
		return nil, errors.New("public8288.region requires 32 bytes")
	}
	newRunner := dependency8288.NewPublicRunner
	if cfg.Public8288Scheduled {
		newRunner = dependency8288.NewScheduledPublicRunner
	}
	if cfg.Public8288Economic {
		newRunner = dependency8288.NewEconomicPublicRunner
	}
	if cfg.Public8288PairSocket != "" {
		newRunner = func(c v6.Config) (*dependency8288.Runner, error) {
			return dependency8288.NewPairedPublicRunnerWithCapacity(c, cfg.Public8288PairSocket, cfg.Public8288PairDir, cfg.Public8288PairLowCapacity)
		}
	}
	return newRunner(v6.Config{FreshPipeline: cfg.Public8288FreshPipeline, Session: cfg.Public8288Session, Package: cfg.Public8288Package, Socket: cfg.Public8288Socket, Region: [32]byte(region), Generation: cfg.Public8288Generation, Backend: cfg.Public8288Backend, Scope: g.Hash(), CacheDir: cfg.ResolvePath("proof-cache")})
}
