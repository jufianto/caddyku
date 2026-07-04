package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/jufianto/caddyku/internal"
	"github.com/spf13/cobra"
)

var upgradeCheck bool

var upgradeCmd = &cobra.Command{
	Use:   "upgrade",
	Short: "Upgrade caddyku to the latest release",
	Example: `  caddyku upgrade
  caddyku upgrade --check`,
	RunE: func(cmd *cobra.Command, args []string) error {
		rel, err := internal.LatestRelease()
		if err != nil {
			return err
		}
		latest := strings.TrimPrefix(rel.TagName, "v")

		fmt.Printf("Current version: %s\n", version)
		fmt.Printf("Latest release:  %s\n", latest)

		if latest == version {
			fmt.Println("Already up to date.")
			return nil
		}
		if upgradeCheck {
			fmt.Println("Run 'caddyku upgrade' to install it.")
			return nil
		}
		if version == "dev" {
			fmt.Println("note: this is a source build; it will be replaced with the latest release binary")
		}

		assetName := internal.UpgradeAssetName(runtime.GOOS, runtime.GOARCH)
		asset := rel.Asset(assetName)
		if asset == nil {
			return fmt.Errorf("release %s has no asset for %s/%s (%s)", rel.TagName, runtime.GOOS, runtime.GOARCH, assetName)
		}
		sumsAsset := rel.Asset("checksums.txt")
		if sumsAsset == nil {
			return fmt.Errorf("release %s has no checksums.txt", rel.TagName)
		}

		fmt.Printf("Downloading %s...\n", assetName)
		archive, err := internal.DownloadAsset(asset)
		if err != nil {
			return err
		}
		sums, err := internal.DownloadAsset(sumsAsset)
		if err != nil {
			return err
		}

		expected, ok := internal.ParseChecksums(string(sums))[assetName]
		if !ok {
			return fmt.Errorf("checksums.txt has no entry for %s", assetName)
		}
		if err := internal.VerifyChecksum(archive, expected); err != nil {
			return err
		}

		binData, err := internal.ExtractBinary(archive, assetName)
		if err != nil {
			return err
		}

		exe, err := os.Executable()
		if err != nil {
			return err
		}
		if resolved, err := filepath.EvalSymlinks(exe); err == nil {
			exe = resolved
		}

		if err := internal.ReplaceExecutable(exe, binData); err != nil {
			return err
		}
		fmt.Printf("Upgraded %s to %s\n", exe, rel.TagName)
		return nil
	},
}

func init() {
	upgradeCmd.Flags().BoolVar(&upgradeCheck, "check", false, "only check whether a newer release exists")
	rootCmd.AddCommand(upgradeCmd)
}
