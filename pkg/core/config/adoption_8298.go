package config

import "errors"

// DeferredAdoptionRevision pins the latest inspected EIP-8298 candidate.
// Empty revision retains the separately archived historical adapters.
const DeferredAdoptionRevision = "8e888ebe08b05a45f217ab066331962cc1104a34"

func (c *ChainConfig) IsLatestAdoption(time uint64) bool {
	return c.IsEIP8298Deferred(time) && c.EIP8298Revision == DeferredAdoptionRevision
}

func (c *ChainConfig) validateAdoption8298() error {
	if c.EIP8298Revision == "" {
		return nil
	}
	if c.EIP8298Revision != DeferredAdoptionRevision || c.EIP8298Time == nil || c.EIP8298DeferredTime == nil || *c.EIP8298Time != *c.EIP8298DeferredTime {
		return errors.New("unknown or unscheduled code adoption revision")
	}
	if c.GlamsterdanTime == nil || *c.EIP8298Time < *c.GlamsterdanTime {
		return errors.New("latest adoption requires its EIP-8038 gas schedule")
	}
	if c.Proof12714Time != nil && c.Proof12714Revision == "" {
		return errors.New("latest adoption cannot reinterpret the historical PROOF experiment")
	}
	return nil
}
