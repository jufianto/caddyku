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
// Every upstream host of the entry is checked; hosts that cannot be a local
// container (IPs, dotted DNS names, localhost) are skipped, not failed.
func entryStatus(e internal.DomainEntry, running, attached map[string]bool) (string, string, bool) {
	hosts := internal.UpstreamHosts(e)

	display := e.Upstream
	if display == "" {
		if len(hosts) > 0 {
			display = "(body) " + strings.Join(hosts, ", ")
		} else {
			display = "(custom body)"
		}
	}

	if len(hosts) == 0 {
		return display, "skipped (no upstream to check)", true
	}

	external := 0
	for _, host := range hosts {
		switch {
		case running[host] && attached[host]:
		case running[host]:
			return display, host + " not on " + internal.CaddyNetwork, false
		case internal.ExternalHost(host):
			external++
		default:
			return display, host + " not running", false
		}
	}
	if external == len(hosts) {
		return display, "skipped (external upstream)", true
	}
	return display, "OK", true
}

func init() {
	rootCmd.AddCommand(statusCmd)
}
