package commands

import (
	"github.com/google/uuid"
	"github.com/pureinsights/discovery-cli/v2/internal/cli"
)

const (
	// LongEnableNoNames is the message used in the Long field of the Enable commands that do not support deleting by name.
	LongEnableNoNames string = "enable is the command used to enable Discovery %[2]s's %[1]ss. The user must send a UUID to enable a specific %[1]s. If no UUID is given, then an error is returned. This command does not support referencing an entity by name."
	// LongEnableSearch is the message used in the Long field of the Enable commands that support deleting by name and ID.
	LongEnableSearch string = "enable is the command used to enable Discovery %[2]s's %[1]ss. The user must send a name or UUID to enable a specific %[1]s."
)

// EnableCommand is the function that executes the enable operation for the enable commands that do not work with names.
func EnableCommand(id string, d cli.Discovery, client cli.Enabler, config commandConfig) error {
	err := CheckCredentials(d, config.profile, config.componentName, config.url)
	if err != nil {
		return err
	}

	enableId, err := uuid.Parse(id)
	if err != nil {
		return cli.NewErrorWithCause(cli.ErrorExitCode, err, "Could not convert given id %q to UUID. This command does not support referencing an entity by name.", id)
	}
	printer := cli.GetObjectPrinter(config.output)
	return d.EnableEntity(client, enableId, printer)
}

// SearchEnableCommand is the function that executes the enable operation for the enable commands that can also work with names.
func SearchEnableCommand(id string, d cli.Discovery, client cli.SearchEnabler, config commandConfig) error {
	err := CheckCredentials(d, config.profile, config.componentName, config.url)
	if err != nil {
		return err
	}

	printer := cli.GetObjectPrinter(config.output)
	return d.SearchEnableEntity(client, id, printer)
}
