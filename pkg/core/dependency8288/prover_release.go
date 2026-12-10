package dependency8288

import (
	"context"
	"net/http"
	"time"
)

// Release housekeeping cannot delay a received proof's independent local check.
// Owned workers and a bounded queue avoid an unbounded goroutine per result.
func (p *RemoteProver) startReleases() {
	p.releases = make(chan string, 32)
	p.releaseWG.Add(2)
	for range 2 {
		go func() {
			defer p.releaseWG.Done()
			for id := range p.releases {
				p.releaseNow(id)
			}
		}()
	}
}

func (p *RemoteProver) releaseNow(id string) {
	ctx, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
	defer cancel()
	_, _, _ = p.request(ctx, http.MethodDelete, "/v5/jobs/"+id, nil)
}

func (p *RemoteProver) releaseJob(id string) {
	if p.releases == nil {
		p.releaseNow(id)
		return
	}
	p.releaseMu.Lock()
	if p.releaseClosed {
		p.releaseMu.Unlock()
		return
	}
	select {
	case p.releases <- id:
		p.releaseMu.Unlock()
	default:
		p.releaseMu.Unlock()
		// Backpressure keeps resource reservations bounded during an outage.
		p.releaseNow(id)
	}
}
