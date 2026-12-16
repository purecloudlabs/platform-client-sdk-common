package config

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/spf13/viper"
	"sigs.k8s.io/yaml"
)

const (
	fakeSecret   = "FAKE-client-secret-0001"
	fakeToken    = "FAKE-access-token-0002"
	fakeProxyPw  = "FAKE-proxy-pw-0003"
	fakeGatewayP = "FAKE-gateway-pw-0004"
)

// testConfig loads a fake profile into a fresh viper instance.
func testConfig(t *testing.T) *configuration {
	viper.Reset()
	t.Cleanup(viper.Reset)
	viper.Set("test.environment", "mypurecloud.com")
	viper.Set("test.client_credentials", "client-id")
	viper.Set("test.client_secret", fakeSecret)
	viper.Set("test.access_token", fakeToken)
	viper.Set("test.proxy_protocol", "http")
	viper.Set("test.proxy_username", "u")
	viper.Set("test.proxy_password", fakeProxyPw)
	viper.Set("test.gateway_protocol", "http")
	viper.Set("test.gateway_username", "u")
	viper.Set("test.gateway_password", fakeGatewayP)
	return &configuration{
		profileName:          "test",
		proxyConfiguration:   getProxyConfig("test"),
		gatewayConfiguration: getGateWayConfig("test"),
	}
}

var allSecrets = []string{fakeSecret, fakeToken, fakeProxyPw, fakeGatewayP}

func TestMaskedStringHidesSecrets(t *testing.T) {
	out := testConfig(t).MaskedString()
	for _, s := range allSecrets {
		if strings.Contains(out, s) {
			t.Fatalf("masked output contains secret %q", s)
		}
	}
	if !strings.Contains(out, SecretMask) || !strings.Contains(out, "client-id") {
		t.Fatalf("expected mask and non-secret fields in output: %s", out)
	}
}

func TestStringKeepsSecrets(t *testing.T) {
	out := testConfig(t).String()
	for _, s := range allSecrets {
		if !strings.Contains(out, s) {
			t.Fatalf("unmasked output is missing %q", s)
		}
	}
}

func TestMaskedStringEmptySecretsStayEmpty(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	viper.Set("p.environment", "mypurecloud.com")
	out := (&configuration{profileName: "p"}).MaskedString()
	if strings.Contains(out, SecretMask) {
		t.Fatalf("empty secrets should not show a mask: %s", out)
	}
}

func TestMaskedStringJSONAndYAML(t *testing.T) {
	out := testConfig(t).MaskedString()
	var m map[string]interface{}
	if err := json.Unmarshal([]byte(out), &m); err != nil {
		t.Fatalf("masked output is not valid JSON: %v", err)
	}
	if m["clientSecret"] != SecretMask || m["accessToken"] != SecretMask {
		t.Fatalf("secret fields not masked: %v", m)
	}
	y, err := yaml.JSONToYAML([]byte(out))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range allSecrets {
		if strings.Contains(string(y), s) {
			t.Fatalf("YAML output contains secret %q", s)
		}
	}
}
