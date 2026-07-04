package cmd

import (
	"fmt"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/jufianto/caddyku/internal"
	"github.com/spf13/cobra"
)

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Check the proxy, the network, and every domain's upstream container",
	RunE: func(cmd *cobra.Command, args []string) error {
		problems := 0

		proxyID, err := internal.ComposeRunningID(proxyDir, caddyService)
		if err != nil {
			return err
		}
		if proxyID == "" {
			problems++
			fmt.Printf("caddy-proxy: NOT RUNNING (cd %s && docker compose up -d)\n", proxyDir)
		} else {
			name, err := internal.ContainerName(proxyID)
			if err != nil {
				return err
			}
			fmt.Printf("caddy-proxy: running (%s)\n", name)
		}

		attached, netExists, err := internal.NetworkContainerNames(internal.CaddyNetwork)
		if err != nil {
			return err
		}
		if netExists {
			fmt.Printf("%s:   exists (%d container(s) attached)\n", internal.CaddyNetwork, len(attached))
		} else {
			problems++
			fmt.Printf("%s:   MISSING (it is created when the proxy starts)\n", internal.CaddyNetwork)
		}

		running, err := internal.RunningContainerNames()
		if err != nil {
			return err
		}

		content, err := internal.ReadCaddyfile(caddyfilePath())
		if err != nil {
			return err
		}
		blocks := internal.ParseManagedBlocks(content)

		if len(blocks) == 0 {
			fmt.Println("\nNo managed domains in the Caddyfile.")
		} else {
			fmt.Println()
			w := tabwriter.NewWriter(os.Stdout, 2, 4, 3, ' ', 0)
			fmt.Fprintln(w, "DOMAIN\tUPSTREAM\tSTATUS")
			for _, b := range blocks {
				for _, e := range b.Entries {
					upstream, status, ok := entryStatus(e, running, attached)
					if !ok {
						problems++
					}
					fmt.Fprintf(w, "%s\t%s\t%s\n", e.Domain, upstream, status)
				}
			}
			w.Flush()
		}

		if problems > 0 {
			return fmt.Errorf("%d problem(s) found", problems)
		}
		return nil
	},
}

// entryStatus checks one domain's route and returns the upstream to display,
// the verdict, and whether the entry is healthy (skipped counts as healthy).
func entryStatus(e internal.DomainEntry, running, attached map[string]bool) (string, string, bool) {
	if e.Upstream == "" {
		return "(custom body)", "skipped", true
	}
	host, _, _ := strings.Cut(strings.Fields(e.Upstream)[0], ":")
	switch {
	case !running[host]:
		return e.Upstream, "container not running", false
	case !attached[host]:
		return e.Upstream, "container not on " + internal.CaddyNetwork, false
	}
	return e.Upstream, "OK", true
}

func init() {
	rootCmd.AddCommand(statusCmd)
}
