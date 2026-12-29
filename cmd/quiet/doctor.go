package main

import (
	"context"
	"net"
	"sort"
	"sync"
	"time"

	"github.com/thomaschiari/quiet/internal/preview"
)

const doctorProbeLimit = 64

type lookupIP func(context.Context, string) ([]net.IPAddr, error)

// Check verified names only. Never issue HTTP requests to blocked sites.
// Limit work and use the client's resolver rather than running network
// probes under the daemon's root privileges or holding the Store mutex.
func checkResolver(names []string, lookup lookupIP) *preview.ResolverReport {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	limit := min(len(names), doctorProbeLimit)
	report := &preview.ResolverReport{Checked: limit, Skipped: len(names) - limit}
	if limit == 0 {
		return report
	}
	jobs := make(chan string, limit)
	for _, name := range names[:limit] {
		jobs <- name
	}
	close(jobs)
	var mu sync.Mutex
	var wg sync.WaitGroup
	for i := 0; i < min(8, limit); i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for name := range jobs {
				ips, err := lookup(ctx, name)
				mu.Lock()
				switch {
				case err != nil || len(ips) == 0:
					report.Inconclusive = append(report.Inconclusive, name)
				default:
					sinkholed := true
					for _, addr := range ips {
						if !addr.IP.IsUnspecified() {
							sinkholed = false
							break
						}
					}
					if sinkholed {
						report.Sinkholed++
					} else {
						report.Unexpected = append(report.Unexpected, name)
					}
				}
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	sort.Strings(report.Unexpected)
	sort.Strings(report.Inconclusive)
	return report
}

func diagnose(out *preview.Reply) {
	if out.Engine != "HEALTHY" && len(out.Verified) == 0 {
		return
	}
	out.Resolver = checkResolver(out.Verified, net.DefaultResolver.LookupIPAddr)
	if len(out.Resolver.Unexpected) > 0 && out.Code == 0 {
		out.Code = 7
		out.Error = "Local resolver returned non-blocking addresses for verified hosts entries."
	}
}
