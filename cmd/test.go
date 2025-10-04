package cmd

import (
	"log/slog"

	"github.com/moby/moby/client"
	"github.com/spf13/cobra"
)

var TestCMD = cobra.Command{
	Use: "noop",
	Run: func(cmd *cobra.Command, args []string) {
		cli, err := client.NewClientWithOpts(
			client.FromEnv,
			client.WithAPIVersionNegotiation(),
		)
		if err != nil {
			slog.Error(err.Error())
			return
		}
		defer cli.Close()
	},
}
