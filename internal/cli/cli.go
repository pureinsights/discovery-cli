package cli

import (
	"github.com/google/uuid"
	discoveryPackage "github.com/pureinsights/discovery-cli/v2/discovery"
	"github.com/pureinsights/discovery-cli/v2/internal/iostreams"
	"github.com/spf13/viper"
	"github.com/tidwall/gjson"
)

// Discovery is the interface for the struct that represents Discovery.
// This interface allows mocking Discovery in tests.
type Discovery interface {
	IOStreams() *iostreams.IOStreams
	Config() *viper.Viper
	ConfigPath() string
	SaveConfigFromUser(profile string) error
	SaveCoreConfigFromUser(profile string) error
	SaveIngestionConfigFromUser(profile string) error
	SaveQueryFlowConfigFromUser(profile string) error
	SaveStagingConfigFromUser(profile string) error
	PrintConfigToUser(profile string, sensitive bool) error
	PrintCoreConfigToUser(profile string, sensitive bool) error
	PrintIngestionConfigToUser(profile string, sensitive bool) error
	PrintQueryFlowConfigToUser(profile string, sensitive bool) error
	PrintStagingConfigToUser(profile string, sensitive bool) error
	GetFiles(client CoreFileController, keys []string, output string, printer Printer) error
	GetFileList(client CoreFileController, printer Printer) error
	StoreFiles(client CoreFileController, key string, recursive bool, printer Printer) error
	DeleteFile(client CoreFileController, key string, printer Printer) error
	GetEntity(client Getter, id uuid.UUID, printer Printer) error
	GetEntities(client Getter, printer Printer) error
	searchEntity(client Searcher, id string) (gjson.Result, error)
	SearchEntity(client Searcher, id string, printer Printer) error
	SearchEntities(client Searcher, filter gjson.Result, printer Printer) error
	UpsertEntities(client Creator, configurations gjson.Result, abortOnError bool, printer Printer) error
	SearchUpsertEntities(client SearchCreator, configurations gjson.Result, abortOnError bool, printer Printer) error
	DeleteEntity(client Deleter, id uuid.UUID, printer Printer) error
	EnableEntity(client Enabler, id uuid.UUID, printer Printer) error
	DisableEntity(client Enabler, id uuid.UUID, printer Printer) error
	SearchDeleteEntity(client SearchDeleter, name string, printer Printer) error
	SearchDumpBucket(client Searcher, contentProvider func(string) StagingContentController, nameOrID string, config DumpConfig, printer Printer) error
	SearchCountBucket(client Searcher, contentProvider func(string) StagingContentController, nameOrID string, filters gjson.Result, printer Printer) error
	SearchEnableEntity(client SearchEnabler, name string, printer Printer) error
	SearchDisableEntity(client SearchEnabler, name string, printer Printer) error
	StartSeed(client IngestionSeedController, name string, scanType discoveryPackage.ScanType, properties gjson.Result, printer Printer) error
	HaltSeed(client IngestionSeedController, name string, printer Printer) error
	HaltSeedExecution(client IngestionSeedExecutionController, execution uuid.UUID, printer Printer) error
	ResetSeed(client IngestionSeedController, name string, printer Printer) error
	AppendSeedRecord(seed gjson.Result, client RecordGetter, id string, printer Printer) error
	AppendSeedRecords(seed gjson.Result, client RecordGetter, printer Printer) error
	SeedExecution(client SeedExecutionGetter, seedExecutionId uuid.UUID, summarizers map[string]Summarizer, details bool, printer Printer) error
	StatusOfSeedExecutions(executionClient SeedExecutionGetter, recordClient RecordGetter, printer Printer) error
	ExportEntitiesFromClient(client BackupRestore, path string, printer Printer) error
	ExportEntitiesFromClients(clients []BackupRestoreClientEntry, path string, printer Printer) error
	ImportEntitiesToClient(client BackupRestore, path string, onConflict discoveryPackage.OnConflict, printer Printer) error
	ImportEntitiesToClients(clients []BackupRestoreClientEntry, path string, onConflict discoveryPackage.OnConflict, printer Printer) error
	StatusCheck(client StatusChecker, product string, printer Printer) error
	StatusCheckOfClients(clients []StatusCheckClientEntry, printer Printer) error
	PingServer(client ServerPinger, server string, printer Printer) error
	EnableEntity(client Enabler, nameOrId string, printer Printer) error
	DisableEntity(client Enabler, nameOrId string, printer Printer) error
	Deploy(fileClient CoreFileController, clients []BackupRestoreClientEntry, path string, printer Printer) error
}

// Discovery is the struct that has the implementation of Discovery's CLI.
type discovery struct {
	config          *viper.Viper
	configPath      string
	iostreams       *iostreams.IOStreams
	partialExitCode ExitCode
}

// PartialExitCode returns the exit code recorded by a command that finished with partial failures.
func (d discovery) PartialExitCode() ExitCode {
	return d.partialExitCode
}

// markFailed records a partial failure so the CLI exits with ErrorExitCode without printing a new error message.
func (d *discovery) markFailed() {
	d.partialExitCode = ErrorExitCode
}

// IOStreams is a getter method to obtain the CLI's IO streams.
func (d discovery) IOStreams() *iostreams.IOStreams {
	return d.iostreams
}

// Config is a getter method to get Discovery's Viper configuration.
func (d discovery) Config() *viper.Viper {
	return d.config
}

// NewDiscovery is a constructor of the discovery struct.
func NewDiscovery(io *iostreams.IOStreams, config *viper.Viper, configPath string) *discovery {
	return &discovery{
		config:          config,
		iostreams:       io,
		configPath:      configPath,
		partialExitCode: SuccessExitCode,
	}
}

// ConfigPath returns the path that contains Discovery's configuration.
func (d discovery) ConfigPath() string {
	return d.configPath
}
