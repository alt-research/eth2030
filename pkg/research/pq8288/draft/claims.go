package pq8288

import (
	"errors"
	shared "github.com/eth2030/eth2030/core/proof12714"
	"github.com/eth2030/eth2030/core/types"
	"github.com/eth2030/eth2030/core/vm"
)

type resolvedClaim struct{ verifier, key, message [32]byte }

// Claims is an immutable membership set created only after every named protocol
// claim has verified. Contract verifiers require the pure EVM path, not this API.
type Claims struct{ set map[resolvedClaim]struct{} }

func (t *Transaction) VerifyProtocolClaims(verifiers shared.Verifiers) (*Claims, error) {
	if t.revision != Proof040 || len(t.stripped) != 0 {
		return nil, ErrComposition
	}
	if err := verifiers.Validate(); err != nil {
		return nil, err
	}
	h, err := t.SigningHash()
	if err != nil {
		return nil, err
	}
	set := make(map[resolvedClaim]struct{})
	for i, f := range t.p.Frames {
		if f.Mode != types.ModeProof12714 {
			break
		}
		c, err := t.p.Claim(i)
		if err != nil {
			return nil, err
		}
		scheme, err := verifiers.Scheme(c.Verifier)
		if err != nil {
			return nil, err
		}
		if f.Limits.Execution < 100 {
			return nil, errors.New("protocol verifier entry gas")
		}
		if _, _, err = shared.VerifyBuiltin(scheme, c.Input(h), f.Limits.Execution-100); err != nil {
			return nil, err
		}
		if c.Message == (types.Hash{}) {
			c.Message = h
		}
		var v [32]byte
		copy(v[12:], c.Verifier[:])
		set[resolvedClaim{v, c.Key, c.Message}] = struct{}{}
	}
	return &Claims{set: set}, nil
}

// PQPolicyCode embeds an application-selected trusted verifier and authorized
// public key. It returns HASCLAIM(verifier,key,TXPARAM(0x08)), not a proof index.
func PQPolicyCode(verifier types.Address, key [32]byte) []byte {
	code := []byte{0x60, 8, 0xb0, 0x7f}
	code = append(code, key[:]...)
	code = append(code, 0x73)
	code = append(code, verifier[:]...)
	return append(code, 0xb4, 0x5f, 0x52, 0x60, 32, 0x5f, 0xf3)
}

// AuthorizePQ evaluates only the fixed-key application-policy component. It
// does not APPROVE, charge fees, migrate an account or execute transaction bodies.
func (t *Transaction) AuthorizePQ(verifiers shared.Verifiers, authorizedKey [32]byte) error {
	claims, err := t.VerifyProtocolClaims(verifiers)
	if err != nil {
		return err
	}
	h, err := t.SigningHash()
	if err != nil {
		return err
	}
	out, _, err := vm.EvaluateClaimPolicy8141(PQPolicyCode(verifiers.LeanSPHINCS, authorizedKey), nil, 1000, h, 0, claims.HasClaim)
	if err != nil {
		return err
	}
	if len(out) != 32 || out[31] != 1 {
		return errors.New("PQ policy does not authorize transaction")
	}
	return nil
}

// DefaultAuthorization checks the latest candidate's empty-code VERIFY policy.
// The caller must separately establish that the resolved account has empty code;
// this offline component never reads account state or applies APPROVE effects.
func (t *Transaction) DefaultAuthorization(index int, verifiers shared.Verifiers) error {
	if index < 0 || index >= len(t.p.Frames) {
		return errors.New("frame index")
	}
	f := t.p.Frames[index]
	if f.Mode != types.ModeVerify || f.Flags&3 == 0 || len(f.Data) != 0 {
		return errors.New("default VERIFY requires empty data and approval scope")
	}
	claims, err := t.VerifyProtocolClaims(verifiers)
	if err != nil {
		return err
	}
	target := t.p.Sender
	if f.Target != nil {
		target = *f.Target
	}
	var v, key [32]byte
	copy(v[12:], verifiers.Secp256k1[:])
	copy(key[12:], target[:])
	h, err := t.SigningHash()
	if err != nil {
		return err
	}
	if !claims.HasClaim(v, key, h) {
		return errors.New("default target did not sign transaction")
	}
	return nil
}

// HasClaim compares full words. A zero message is literal; resolution applies
// only to the encoded declaration. It does not expose a proof by index.
func (c *Claims) HasClaim(verifier, key, message [32]byte) bool {
	if c == nil {
		return false
	}
	_, ok := c.set[resolvedClaim{verifier, key, message}]
	return ok
}
