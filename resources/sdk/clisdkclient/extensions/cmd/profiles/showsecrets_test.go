package profiles

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/viper"
)

const (
	fakeSecret = "FAKE-client-secret-0001"
	fakeToken  = "FAKE-access-token-0002"
	fakePw     = "FAKE-gateway-pw-0003"
)

type fakeMaskable struct{}

func (fakeMaskable) String() string       { return "clear" }
func (fakeMaskable) MaskedString() string { return "masked" }

func TestProfileString(t *testing.T) {
	if got := profileString(fakeMaskable{}, false); got != "masked" {
		t.Errorf("default: got %q, want masked", got)
	}
	if got := profileString(fakeMaskable{}, true); got != "clear" {
		t.Errorf("show secrets: got %q, want clear", got)
	}
}

// runGet runs `profiles get test` against a fake config file and returns stdout.
func runGet(t *testing.T, show bool) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.toml")
	toml := "[test]\nenvironment = \"mypurecloud.com\"\nclient_credentials = \"id\"\nclient_secret = \"" + fakeSecret +
		"\"\naccess_token = \"" + fakeToken + "\"\ngateway_protocol = \"http\"\ngateway_username = \"u\"\ngateway_password = \"" + fakePw + "\"\n"
	if err := os.WriteFile(path, []byte(toml), 0600); err != nil {
		t.Fatal(err)
	}
	viper.Reset()
	t.Cleanup(viper.Reset)
	viper.SetConfigFile(path)
	showSecrets = show
	t.Cleanup(func() { showSecrets = false })

	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w
	currentProfileCmd.Run(currentProfileCmd, []string{"test"})
	w.Close()
	os.Stdout = old
	out, _ := io.ReadAll(r)
	return string(out)
}

func TestGetMasksSecretsByDefault(t *testing.T) {
	out := runGet(t, false)
	for _, s := range []string{fakeSecret, fakeToken, fakePw} {
		if strings.Contains(out, s) {
			t.Errorf("output leaks %q: %s", s, out)
		}
	}
	if !strings.Contains(out, "********") {
		t.Errorf("expected mask in output: %s", out)
	}
}

func TestGetShowSecretsRestoresClearText(t *testing.T) {
	out := runGet(t, true)
	for _, s := range []string{fakeSecret, fakeToken, fakePw} {
		if !strings.Contains(out, s) {
			t.Errorf("output missing %q: %s", s, out)
		}
	}
}
