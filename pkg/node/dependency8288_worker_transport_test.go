package node

import (
	"strings"
	"testing"
)

func TestDependency8288WorkerTransportConfigurationIsExplicit(t *testing.T) {
	for _, transport := range []string{"", "serve-one", "framed-v1", "unsupported"} {
		cfg := DefaultConfig()
		cfg.Dependency8288WorkerTransport = transport
		err := cfg.Validate()
		if transport == "unsupported" {
			if err == nil || !strings.Contains(err.Error(), "worker transport") {
				t.Fatal("invalid worker transport accepted", err)
			}
		} else if err != nil {
			t.Fatal(transport, err)
		}
	}
	if DefaultConfig().Dependency8288WorkerTransport != "" {
		t.Fatal("retained default transport changed")
	}
}
