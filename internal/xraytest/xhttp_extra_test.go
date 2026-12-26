package xraytest

import (
	"encoding/json"
	"net/url"
	"testing"
)

func TestXHTTPExtraSurvivesEndpointReplacement(t *testing.T) {
	const extra = `{"xPaddingObfsMode":true,"xPaddingMethod":"tokenish","xPaddingPlacement":"queryInHeader"}`
	for _, prefix := range []string{
		"vless://00000000-0000-4000-8000-000000000000@example.org:443?",
		"trojan://example-password@example.org:443?",
	} {
		params := url.Values{
			"type": {"xhttp"}, "security": {"tls"}, "sni": {"example.org"},
			"host": {"example.org"}, "path": {"/"}, "mode": {"stream-one"}, "extra": {extra},
		}
		profile, err := ParseProxyURL(prefix + params.Encode())
		if err != nil {
			t.Fatal(err)
		}
		swapped := profile.WithEndpoint("192.0.2.10", 443)
		encoded, err := json.Marshal(buildStreamSettings(swapped)["xhttpSettings"])
		if err != nil {
			t.Fatal(err)
		}
		var settings struct {
			Extra json.RawMessage `json:"extra"`
		}
		if err := json.Unmarshal(encoded, &settings); err != nil {
			t.Fatal(err)
		}
		if got := string(settings.Extra); got != extra {
			t.Errorf("%s Xray extra = %q, want %q", profile.Protocol, got, extra)
		}
		roundTrip, err := ParseProxyURL(swapped.ToShareURL())
		if err != nil {
			t.Fatal(err)
		}
		if got := string(roundTrip.XHTTPExtra); got != extra {
			t.Errorf("%s share-link extra = %q, want %q", profile.Protocol, got, extra)
		}
	}
}

func TestXHTTPExtraRejectsNonObjects(t *testing.T) {
	for _, raw := range []string{"null", "[]", "true", "{"} {
		if _, err := parseXHTTPExtra(raw); err == nil {
			t.Errorf("expected an error for %q", raw)
		}
	}
}
