package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/thomaschiari/quiet/internal/policy"
	"github.com/thomaschiari/quiet/internal/preview"
)

func TestResolverReport(t *testing.T) {
	names := []string{"blocked.example", "mixed.example", "failed.example", "empty.example"}
	report := checkResolver(names, func(_ context.Context, name string) ([]net.IPAddr, error) {
		switch name {
		case "blocked.example":
			return []net.IPAddr{{IP: net.IPv4zero}, {IP: net.IPv6zero}}, nil
		case "mixed.example":
			return []net.IPAddr{{IP: net.IPv4zero}, {IP: net.ParseIP("192.0.2.1")}}, nil
		case "failed.example":
			return nil, errors.New("lookup failed")
		default:
			return nil, nil
		}
	})
	if report.Checked != 4 || report.Sinkholed != 1 || len(report.Unexpected) != 1 || report.Unexpected[0] != "mixed.example" || len(report.Inconclusive) != 2 || report.Skipped != 0 {
		t.Fatal(report)
	}
	var b bytes.Buffer
	render(&b, &b, preview.Reply{
		Engine: "HEALTHY", Verified: names, Desired: []string{"example.org"},
		DNSCacheStatus: "FLUSHED", DNSCacheFlushedAt: time.Now(), Resolver: report,
	}, policy.Request{Op: "doctor"}, true, "quietly")
	for _, want := range []string{
		"Configured active domains: 1", "verified hostnames: 4", "last flush succeeded",
		"1/4 returned only blocking addresses", "Non-blocking addresses: mixed.example",
		"Inconclusive: empty.example, failed.example", "Browser connections, caches and unlisted subdomains are not verified.",
	} {
		if !strings.Contains(b.String(), want) {
			t.Fatal(want, b.String())
		}
	}
}

func TestResolverProbeLimit(t *testing.T) {
	names := make([]string, doctorProbeLimit+3)
	for i := range names {
		names[i] = fmt.Sprintf("host%d.example", i)
	}
	report := checkResolver(names, func(_ context.Context, _ string) ([]net.IPAddr, error) {
		return []net.IPAddr{{IP: net.IPv4zero}}, nil
	})
	if report.Checked != doctorProbeLimit || report.Sinkholed != doctorProbeLimit || report.Skipped != 3 {
		t.Fatal(report)
	}
}
