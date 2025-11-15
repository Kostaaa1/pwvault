package cmd

import (
	"os"

	"github.com/Kostaaa1/pass/internal/pwvault"
	"github.com/spf13/cobra"
)

var (
	appName         = "Password Vault"
	copy            = false
	entriesToImport = []string{}
	entriesToExport = []string{}
)

var rootCmd = &cobra.Command{
	Use:   "pwvault",
	Short: "Simple password manager",
	Long:  ``,
	Args:  cobra.MaximumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		if len(entriesToImport) > 0 {

			pwvault.ImportEntries(entriesToImport[0])
			return
		}

		if len(entriesToExport) > 0 {
			return
		}

		if len(args) == 0 {
			lsCmd.Run(cmd, args)
			return
		}

		showCmd.Run(cmd, args)
	},
}

func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().BoolVarP(&copy, "copy", "c", false, "copy to clipboard")
	// rootCmd.Flags().StringArrayVarP(&output, "import", "i", entriesToImport, "Import passwords from csv|json|yaml")
	rootCmd.Flags().StringArrayVarP(&entriesToImport, "import", "i", entriesToImport, "Import passwords from csv|json|yaml")
	rootCmd.Flags().StringArrayVarP(&entriesToExport, "export", "e", entriesToExport, "Export passwords to csv|json|yaml")
}
