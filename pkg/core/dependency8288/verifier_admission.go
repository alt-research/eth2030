package dependency8288

import (
	"context"
	"fmt"
)

// Waiting validation is bounded independently of the number of active workers.
// Keep requests unencoded until admitted: each active JSON request may be large.
const maxWaitingVerifications = 16

func verificationAction(action string) bool {
	switch action {
	case "verify", "verify_header", "verify_direct", "verify_xmss":
		return true
	default:
		return false
	}
}

// acquireJob counts waiting jobs before releasing mu, so Close cancels and joins
// them as well as native work. Proof generation and readiness retain fail-fast
// admission; transient validation contention waits within the caller's deadline.
func (r *Runner) acquireJob(ctx context.Context, action string) (func(), error) {
	r.mu.Lock()
	if r.closed {
		r.mu.Unlock()
		return nil, ErrUnavailable
	}
	if err := ctx.Err(); err != nil {
		r.mu.Unlock()
		return nil, fmt.Errorf("%w: admission: %w", ErrUnavailable, err)
	}
	slots := r.slots
	if action == "prove" && r.prover != nil {
		slots = r.proverSlots
	}
	release := func() { <-slots; r.jobs.Done() }
	select {
	case slots <- struct{}{}:
		r.jobs.Add(1)
		r.mu.Unlock()
		return release, nil
	default:
	}
	if !verificationAction(action) {
		r.mu.Unlock()
		return nil, fmt.Errorf("%w: %w", ErrUnavailable, ErrBusy)
	}
	select {
	case r.verificationWaiters <- struct{}{}:
		r.jobs.Add(1)
		r.mu.Unlock()
	default:
		r.mu.Unlock()
		return nil, fmt.Errorf("%w: %w", ErrUnavailable, ErrBusy)
	}
	select {
	case slots <- struct{}{}:
		<-r.verificationWaiters
		if err := ctx.Err(); err != nil {
			release()
			return nil, fmt.Errorf("%w: verification admission: %w", ErrUnavailable, err)
		}
		if err := r.ctx.Err(); err != nil {
			release()
			return nil, fmt.Errorf("%w: verification admission: %w", ErrUnavailable, err)
		}
		return release, nil
	case <-ctx.Done():
		<-r.verificationWaiters
		r.jobs.Done()
		return nil, fmt.Errorf("%w: verification admission: %w", ErrUnavailable, ctx.Err())
	case <-r.ctx.Done():
		<-r.verificationWaiters
		r.jobs.Done()
		return nil, fmt.Errorf("%w: verification admission: %w", ErrUnavailable, r.ctx.Err())
	}
}
