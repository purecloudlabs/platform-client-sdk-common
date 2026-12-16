package profiles

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var showSecrets bool

type maskable interface {
	String() string
	MaskedString() string
}

// profileString returns the profile as JSON, masking secrets unless showSecrets is set.
func profileString(c maskable, showSecrets bool) string {
	if showSecrets {
		return c.String()
	}
	return c.MaskedString()
}

func addShowSecretsFlag(cmd *cobra.Command) {
	cmd.Flags().BoolVar(&showSecrets, "show-secrets", false, "Include secrets (client secret, access token, proxy/gateway passwords) in clear text. They are masked by default")
}

func warnIfShowingSecrets() {
	if showSecrets {
		fmt.Fprintln(os.Stderr, "Warning: --show-secrets is set, secret values are printed in clear text.")
	}
}

var profileCmd = &cobra.Command{
	Use:   "profiles",
	Short: "Manages the application profiles",
	Long:  `Manages the application profiles`,
}

func init() {
	addShowSecretsFlag(listProfilesCmd)
	addShowSecretsFlag(currentProfileCmd)
}

func Cmdprofiles() *cobra.Command {
	profileCmd.AddCommand(currentProfileCmd)
	profileCmd.AddCommand(createProfilesCmd)
	profileCmd.AddCommand(listProfilesCmd)
	return profileCmd
}
