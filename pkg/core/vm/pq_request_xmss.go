package vm

import (
	"context"
	"errors"
	"fmt"

	"github.com/eth2030/eth2030/core/dependency8288"
	"github.com/eth2030/eth2030/core/pq8288"
	"github.com/eth2030/eth2030/core/types"
)

// These assignments belong exclusively to the private genesis request profile.
// They are not upstream EIP precompile assignments or gas constants.
var PQRequestXMSSAddress = types.PQGenesisXMSSVerifierAddress()

const PQRequestXMSSGas = uint64(13300)

type pqRequestXMSS struct {
	evm    *EVM
	native bool
}

func (p pqRequestXMSS) RequiredGas([]byte) uint64 { return PQRequestXMSSGas }
func (p pqRequestXMSS) Run(input []byte) ([]byte, error) {
	result := make([]byte, 32)
	signatureBytes := 2404
	if p.native {
		signatureBytes = dependency8288.XMSSSignatureBytes
	}
	if len(input) != 32+32+signatureBytes {
		return result, nil
	}
	var key, message [32]byte
	copy(key[:], input[:32])
	copy(message[:], input[32:64])
	ctx := p.evm.Config.Context
	if ctx == nil {
		ctx = context.Background()
	}
	err, rejected := pq8288.ErrUnavailable, pq8288.ErrRejected
	if p.native {
		err, rejected = dependency8288.ErrUnavailable, dependency8288.ErrRejected
		if runner := p.evm.Config.Dependency8288Runner; runner != nil {
			err = runner.VerifyXMSS(ctx, key, message, input[64:])
		}
	} else if runner := p.evm.Config.PQ8288Runner; runner != nil {
		err = runner.VerifyXMSS(ctx, key, message, input[64:])
	}
	if err == nil {
		result[31] = 1
		return result, nil
	}
	if errors.Is(err, rejected) {
		return result, nil
	}
	p.evm.localFailure = fmt.Errorf("private XMSS verification: %w", err)
	return nil, p.evm.localFailure
}

// LocalFailure must be checked by every transaction/system-call transition.
// Contract code cannot turn an unavailable verifier into a consensus outcome.
func (evm *EVM) LocalFailure() error { return evm.localFailure }

func (evm *EVM) ConfigurePQRequestXMSS(base map[types.Address]PrecompiledContract, native ...bool) (map[types.Address]PrecompiledContract, error) {
	if !evm.forkRules.IsPQ8288 && !evm.forkRules.IsDependency8288 {
		return nil, errors.New("private XMSS requires PQ8288")
	}
	if len(native) > 1 {
		return nil, errors.New("ambiguous private XMSS family")
	}
	useNative := len(native) == 1 && native[0]
	if useNative && !evm.forkRules.IsDependency8288 {
		return nil, errors.New("SDK0.22 request verification requires the independent mode5 profile")
	}
	if _, exists := base[PQRequestXMSSAddress]; exists {
		return nil, errors.New("private XMSS address collision")
	}
	out := make(map[types.Address]PrecompiledContract, len(base)+1)
	for address, contract := range base {
		out[address] = contract
	}
	out[PQRequestXMSSAddress] = pqRequestXMSS{evm: evm, native: useNative}
	return out, nil
}
