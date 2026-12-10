package txpool

import "github.com/eth2030/eth2030/core/dependency8288"

// Dependency8288PreparationViews returns immutable admitted origins, including
// standby members. Proving them does not change eligibility or the live frontier.
func (pool *TxPool) Dependency8288PreparationViews() []*dependency8288.VerifiedWrapper {
	pool.mu.RLock()
	defer pool.mu.RUnlock()
	seen := make(map[*dependency8288.VerifiedWrapper]bool)
	var views []*dependency8288.VerifiedWrapper
	for _, tx := range pool.pendingFlatLocked() {
		if view := pool.lookup.mode5Wrappers[tx.Hash()]; view != nil {
			origin := view.Origin()
			if !seen[origin] {
				seen[origin] = true
				views = append(views, origin)
			}
		}
	}
	return views
}
