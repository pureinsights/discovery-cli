package commands

import (
	"github.com/google/uuid"
	"github.com/pureinsights/discovery-cli/v2/internal/cli"
)

const (
	// LongDisableNoNames is the message used in the Long field of the Disable commands that do not support deleting by name.
	LongDisableNoNames string = "disable is the command used to disable Discovery %[2]s's %[1]ss without deleting. The user must send a UUID to disable a specific %[1]s. If no UUID is given, then an error is returned. This command does not support referencing an entity by name."
	// LongDisableSearch is the message used in the Long field of the Disable commands that support deleting by name and ID.
	LongDisableSearch string = "disable is the command used to disable Discovery %[2]s's %[1]ss without deleting. The user must send a name or UUID to disable a specific %[1]s."
)

// DisableCommand is the function that executes the disable operation for the disable commands that do not work with names.
func DisableCommand(id string, d cli.Discovery, client cli.Enabler, config commandConfig) error {
	err := CheckCredentials(d, config.profile, config.componentName, config.url)
	if err != nil {
		return err
	}

	disableId, err := uuid.Parse(id)
	if err != nil {
		return cli.NewErrorWithCause(cli.ErrorExitCode, err, "Could not convert given id %q to UUID. This command does not support referencing an entity by name.", id)
	}
	printer := cli.GetObjectPrinter(config.output)
	return d.DisableEntity(client, disableId, printer)
}

// SearchDisableCommand is the function that executes the disable operation for the disable commands that can also work with names.
func SearchDisableCommand(id string, d cli.Discovery, client cli.SearchEnabler, config commandConfig) error {
	err := CheckCredentials(d, config.profile, config.componentName, config.url)
	if err != nil {
		return err
	}

	printer := cli.GetObjectPrinter(config.output)
	return d.SearchDisableEntity(client, id, printer)
}
