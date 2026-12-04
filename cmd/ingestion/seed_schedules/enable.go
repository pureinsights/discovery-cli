package seed_schedules

import (
	"fmt"

	"github.com/pureinsights/discovery-cli/v2/cmd/commands"
	discoveryPackage "github.com/pureinsights/discovery-cli/v2/discovery"
	"github.com/pureinsights/discovery-cli/v2/internal/cli"
	"github.com/spf13/cobra"
)

// NewEnableCommand creates the seed schedule enable command.
func NewEnableCommand(d cli.Discovery) *cobra.Command {
	get := &cobra.Command{
		Use:   "enable <seed-schedule>",
		Short: "The command that enables seed schedules from Discovery Ingestion.",
		Long:  fmt.Sprintf(commands.LongEnableSearch, "seed schedule", "Ingestion"),
		RunE: func(cmd *cobra.Command, args []string) error {
			profile, err := cmd.Flags().GetString("profile")
			if err != nil {
				return cli.NewErrorWithCause(cli.ErrorExitCode, err, "Could not get the profile")
			}

			vpr := d.Config()

			ingestionClient := discoveryPackage.NewIngestion(vpr.GetString(profile+".ingestion_url"), vpr.GetString(profile+".ingestion_key"))
			return commands.SearchEnableCommand(args[0], d, ingestionClient.SeedSchedules(), commands.GetCommandConfig(profile, vpr.GetString("output"), "Ingestion", "ingestion_url"))
		},
		Args: cobra.ExactArgs(1),
		Example: `	# Enable a seed schedule by id
	discovery ingestion seed-schedule enable e9cec918-69a9-4053-946b-c2538a7a49be

	# Enable a seed schedule by name
	discovery ingestion seed-schedule enable my-seed-schedule`,
	}
	return get
}
