package seeds

import (
	"fmt"
	"github.com/google/uuid"

	"github.com/pureinsights/discovery-cli/v2/cmd/commands"
	discoveryPackage "github.com/pureinsights/discovery-cli/v2/discovery"
	"github.com/pureinsights/discovery-cli/v2/internal/cli"
	"github.com/spf13/cobra"
)

// NewDeleteCommand creates the seed delete command.
func NewDeleteCommand(d cli.Discovery) *cobra.Command {
	var execution string
	get := &cobra.Command{
		Use:   "delete <seed>",
		Short: "The command that deletes seeds from Discovery Ingestion.",
		Long:  fmt.Sprintf(commands.LongDeleteSearch, "seed", "Ingestion"),
		RunE: func(cmd *cobra.Command, args []string) error {
			profile, err := cmd.Flags().GetString("profile")
			if err != nil {
				return cli.NewErrorWithCause(cli.ErrorExitCode, err, "Could not get the profile")
			}

			seed := args[0]

			vpr := d.Config()

			commandConfig :=commands.GetCommandConfig(profile, vpr.GetString("output"), "Ingestion", "ingestion_url")

			ingestionClient := discoveryPackage.NewIngestion(vpr.GetString(profile+".ingestion_url"), vpr.GetString(profile+".ingestion_key"))
			if !cmd.Flags().Changed("execution") {
				return commands.SearchDeleteCommand(seed, d, ingestionClient.Seeds(), commandConfig)
			}

			executionId, err := uuid.Parse(execution)
			if err != nil {
				return cli.NewErrorWithCause(cli.ErrorExitCode, err, "Failed to convert the execution ID to UUID")
			}

			seedsClient := ingestionClient.Seeds()

			seedId, err := cli.GetEntityId(d, seedsClient, seed)
			if err != nil {
				return cli.NewErrorWithCause(cli.ErrorExitCode, err, "Could not get seed %q", seed)
			}
			
			return commands.DeleteCommand(executionId.String(), d, seedsClient.Executions(seedId), commandConfig)
		},
		Args: cobra.ExactArgs(1),
		Example: `	# Delete a seed by id
	discovery ingestion seed delete 04536687-f083-4353-8ecc-b7348e14b748

	# Delete a seed by name
	discovery ingestion seed delete "my-seed"

	# Delete a seed execution
	discovery ingesiton seed delete "my-seed" --execution "01a25b11-1758-797d-ae1a-68423b085f31"`,
	}

	get.Flags().StringVarP(&execution, "execution", "e", "", "the UUID of the execution that will be deleted")

	return get
}
