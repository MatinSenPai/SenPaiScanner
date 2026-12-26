package ui

import (
	"encoding/json"
	"testing"

	"github.com/matinsenpai/senpaiscanner/internal/antidpi"
	"github.com/matinsenpai/senpaiscanner/internal/xraytest"
)

func TestConfigAntiDPIPreservesXHTTPTLS(t *testing.T) {
	previous := CurrentAntiDPI()
	t.Cleanup(func() { SetAntiDPI(previous) })
	SetAntiDPI(antidpi.DefaultProfile())

	for _, transport := range []string{"xhttp", "splithttp"} {
		t.Run(transport, func(t *testing.T) {
			cfg := &xraytest.VLESSConfig{
				Protocol: "vless", UUID: "00000000-0000-4000-8000-000000000000",
				Address: "192.0.2.10", Port: 443, Network: transport,
				Security: "tls", SNI: "example.org", Fingerprint: "chrome",
				ALPN: []string{"h2"}, AntiDPI: configAntiDPI(transport),
			}
			if cfg.AntiDPI.Enabled {
				t.Fatal("interactive Anti-DPI preset still enabled")
			}
			raw, err := xraytest.BuildXrayConfig(cfg, 10808)
			if err != nil {
				t.Fatal(err)
			}
			var config struct {
				Outbounds []struct {
					StreamSettings struct {
						TLSSettings struct {
							Fingerprint string   `json:"fingerprint"`
							ALPN        []string `json:"alpn"`
						} `json:"tlsSettings"`
					} `json:"streamSettings"`
				} `json:"outbounds"`
			}
			if err := json.Unmarshal(raw, &config); err != nil {
				t.Fatal(err)
			}
			tls := config.Outbounds[0].StreamSettings.TLSSettings
			if tls.Fingerprint != "chrome" || len(tls.ALPN) != 1 || tls.ALPN[0] != "h2" {
				t.Fatalf("original TLS settings were overwritten: %+v", tls)
			}
		})
	}
	if !configAntiDPI("ws").Enabled || !CurrentAntiDPI().Enabled {
		t.Fatal("XHTTP validation changed the WebSocket or global profile")
	}
}
