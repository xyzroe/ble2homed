package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/avaksru/ble2homed/pkg/types"
)

func writeTemp(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "homed-ble.conf")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadConfigSources(t *testing.T) {
	path := writeTemp(t, `{"ble": {"adapter": "hci1"},
"sources": [
  {"host": "192.168.1.50"},
  {"name": "Kitchen Hub", "host": "proxy.lan", "port": 6053, "keepalive": 30, "passive_scan": true},
  {"host": "10.0.0.8", "port": 6100}
]}
`)
	cfg, err := LoadConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.BLE.Adapter != "hci1" {
		t.Errorf("adapter = %q", cfg.BLE.Adapter)
	}
	want := []types.ESPHomeSourceConfig{
		{Host: "192.168.1.50", Port: 6053, Keepalive: 20},
		{Host: "proxy.lan", Port: 6053, Name: "Kitchen Hub", Keepalive: 30, PassiveScan: true},
		{Host: "10.0.0.8", Port: 6100, Keepalive: 20},
	}
	if len(cfg.Sources) != len(want) {
		t.Fatalf("sources = %+v", cfg.Sources)
	}
	for i := range want {
		if cfg.Sources[i] != want[i] {
			t.Errorf("sources[%d] = %+v, want %+v", i, cfg.Sources[i], want[i])
		}
		if cfg.Sources[i].PingInterval() != time.Duration(want[i].Keepalive)*time.Second {
			t.Errorf("sources[%d]: keepalive = %s", i, cfg.Sources[i].PingInterval())
		}
	}
}

// A configuration without the new keys behaves as before: the local adapter
// is on and there are no proxies.
func TestLoadConfigBackwardCompatible(t *testing.T) {
	path := writeTemp(t, "{\"ble\": {\"adapter\": \"hci0\"}}")
	cfg, err := LoadConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Sources) != 0 || !cfg.LocalAdapterEnabled() || cfg.BLE.Enabled != nil {
		t.Errorf("sources = %+v, local adapter enabled = %v, ble.enabled = %v",
			cfg.Sources, cfg.LocalAdapterEnabled(), cfg.BLE.Enabled)
	}
	path = writeTemp(t, "{\"ble\": {\"enabled\": false}, \"sources\": [{\"host\": \"192.168.1.50\"}]}")
	cfg, err = LoadConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.LocalAdapterEnabled() || cfg.BLE.Enabled == nil || *cfg.BLE.Enabled {
		t.Errorf("ble.enabled false was not applied: %+v", cfg.BLE.Enabled)
	}
}

func TestLoadConfigRejectsBadSources(t *testing.T) {
	cases := map[string]string{
		"missing host":       "{\"sources\": [{}]}",
		"host with a space":  "{\"sources\": [{\"host\": \"a b\"}]}",
		"port out of range":  "{\"sources\": [{\"host\": \"a\", \"port\": 70000}]}",
		"keepalive too low":  "{\"sources\": [{\"host\": \"a\", \"keepalive\": 4}]}",
		"keepalive too high": "{\"sources\": [{\"host\": \"a\", \"keepalive\": 4000}]}",
		"repeated address":   "{\"sources\": [{\"host\": \"a\"}, {\"host\": \"A\", \"port\": 6053}]}",
		"repeated name":      "{\"sources\": [{\"name\": \"Kitchen\", \"host\": \"a\"}, {\"name\": \"kitchen\", \"host\": \"b\"}]}",
		"unusable name":      "{\"sources\": [{\"name\": \"!!!\", \"host\": \"a\"}]}",
	}
	for name, fixture := range cases {
		if _, err := LoadConfig(writeTemp(t, fixture)); err == nil {
			t.Errorf("%s: configuration accepted", name)
		}
	}
}

// Saving round-trips the sources and the local adapter switch.
func TestSaveConfigSources(t *testing.T) {
	off := false
	path := filepath.Join(t.TempDir(), "homed-ble.conf")
	cfg := DefaultConfig()
	cfg.Sources = []types.ESPHomeSourceConfig{{Host: "192.168.1.50", Port: 6053, Keepalive: 20}}
	cfg.BLE.Enabled = &off
	if err := SaveConfig(cfg, path); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Sources) != 1 || loaded.Sources[0].Host != "192.168.1.50" || loaded.LocalAdapterEnabled() {
		t.Errorf("sources = %+v, local adapter enabled = %v", loaded.Sources, loaded.LocalAdapterEnabled())
	}
}
