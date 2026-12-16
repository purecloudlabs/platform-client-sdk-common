package profiles

import (
	"fmt"
	"os"
	"strings"

	"github.com/mypurecloud/platform-client-sdk-cli/build/gc/config"
	"github.com/mypurecloud/platform-client-sdk-cli/build/gc/logger"
	"github.com/mypurecloud/platform-client-sdk-cli/build/gc/utils"

	"github.com/spf13/cobra"
)

var showSecrets bool

var listProfilesCmd = &cobra.Command{
	Use:   "list",
	Short: "Returns all configured profiles",
	Long:  "Returns all configured profiles. Secrets (client secret, access token, proxy/gateway passwords) are masked unless --show-secrets is set",
	Args:  cobra.NoArgs,

	Run: func(cmd *cobra.Command, args []string) {
		configs, err := config.ListConfigs()
		if err != nil {
			logger.Fatal(err)
		}

		if showSecrets {
			fmt.Fprintln(os.Stderr, "Warning: --show-secrets is set, secret values are printed in clear text.")
		}
		configStrings := make([]string, 0)
		for _, config := range configs {
			configStrings = append(configStrings, profileString(&config, showSecrets))
		}

		var finalJSONString string
		switch len(configStrings) {
		case 0:
			finalJSONString = "[]"
		case 1:
			finalJSONString = fmt.Sprintf("[%s]", configStrings)
		default:
			finalJSONString = fmt.Sprintf("[%s]", strings.Join(configStrings, ","))
		}

		utils.Render(finalJSONString)
	},
}

type maskable interface {
	String() string
	MaskedString() string
}

func profileString(c maskable, showSecrets bool) string {
	if showSecrets {
		return c.String()
	}
	return c.MaskedString()
}

func init() {
	listProfilesCmd.Flags().BoolVar(&showSecrets, "show-secrets", false, "Include secrets (client secret, access token, proxy/gateway passwords) in clear text. They are masked by default")
}

func ListProfileNames() []string {
	configs, err := config.ListConfigs()
	if err != nil {
		logger.Fatal(err)
	}

	profileNameList := make([]string, 0)
	for _, config := range configs {
		profileNameList = append(profileNameList, config.ProfileName())
	}

	return profileNameList
}
