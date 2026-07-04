package cmd

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/jufianto/caddyku/internal"
	"github.com/spf13/cobra"
)

var listCheck bool

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List domains with their project and upstream",
	Example: `  caddyku list
  caddyku list --check`,
	RunE: func(cmd *cobra.Command, args []string) error {
		content, err := internal.ReadCaddyfile(caddyfilePath())
		if err != nil {
			return err
		}
		blocks := internal.ParseManagedBlocks(content)
		unmanaged := internal.UnmanagedDomains(content)

		if len(blocks) == 0 && len(unmanaged) == 0 {
			fmt.Println("No domains found in Caddyfile.")
			return nil
		}

		var running, attached map[string]bool
		if listCheck {
			if running, err = internal.RunningContainerNames(); err != nil {
				return err
			}
			if attached, _, err = internal.NetworkContainerNames(internal.CaddyNetwork); err != nil {
				return err
			}
		}

		w := tabwriter.NewWriter(os.Stdout, 2, 4, 3, ' ', 0)
		if listCheck {
			fmt.Fprintln(w, "PROJECT\tDOMAIN\tUPSTREAM\tSTATUS")
		} else {
			fmt.Fprintln(w, "PROJECT\tDOMAIN\tUPSTREAM")
		}

		for _, b := range blocks {
			for _, e := range b.Entries {
				upstream := e.Upstream
				if upstream == "" {
					upstream = "(custom body)"
				}
				if listCheck {
					_, status, _ := entryStatus(e, running, attached)
					fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", b.Label, e.Domain, upstream, status)
				} else {
					fmt.Fprintf(w, "%s\t%s\t%s\n", b.Label, e.Domain, upstream)
				}
			}
		}
		for _, d := range unmanaged {
			if listCheck {
				fmt.Fprintf(w, "(unmanaged)\t%s\t\t\n", d)
			} else {
				fmt.Fprintf(w, "(unmanaged)\t%s\t\n", d)
			}
		}
		return w.Flush()
	},
}

func init() {
	listCmd.Flags().BoolVar(&listCheck, "check", false, "also check each upstream container (uses docker)")
	rootCmd.AddCommand(listCmd)
}
