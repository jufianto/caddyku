package cmd

import (
	"fmt"

	"github.com/jufianto/caddyku/internal"
	"github.com/spf13/cobra"
)

var (
	removeDomain   string
	removeNoReload bool
	removeDryRun   bool
)

var removeCmd = &cobra.Command{
	Use:     "remove",
	Short:   "Remove a domain block from the Caddyfile",
	Example: `  caddyku remove --domain app.com`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if removeDomain == "" {
			return fmt.Errorf("--domain is required")
		}

		label := sanitizeLabel(removeDomain)

		oldContent, err := internal.ReadCaddyfile(caddyfilePath())
		if err != nil {
			return err
		}
		newContent, err := internal.RemoveBlockContent(oldContent, label)
		if err != nil {
			return err
		}
		if removeDryRun {
			previewCaddyfile(oldContent, newContent)
			return nil
		}
		fmt.Printf("Removing domain block for %s\n", removeDomain)

		return applyCaddyfile(oldContent, newContent, !removeNoReload)
	},
}

func init() {
	removeCmd.Flags().StringVar(&removeDomain, "domain", "", "domain to remove")
	removeCmd.Flags().BoolVar(&removeNoReload, "no-reload", false, "skip caddy reload after removing")
	removeCmd.Flags().BoolVar(&removeDryRun, "dry-run", false, "show the Caddyfile diff without writing or reloading")
	rootCmd.AddCommand(removeCmd)
}
