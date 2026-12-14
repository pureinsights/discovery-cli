package discovery

import (
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/tidwall/gjson"
)

// seedExecutionRecordsClient is the struct that can get the summary of records from a seed execution.
type seedExecutionRecordsClient struct {
	summarizer
}

// newSeedExecutionRecordsClient is the constructor of seedExecutionRecordsClient.
func newSeedExecutionRecordsClient(c seedExecutionsClient, executionId uuid.UUID) seedExecutionRecordsClient {
	return seedExecutionRecordsClient{
		summarizer: summarizer{
			client: newSubClient(c.client, "/"+executionId.String()+"/record"),
		},
	}
}

// seedExecutionJobsClient is the struct that can get the summary of jobs from a seed execution.
type seedExecutionJobsClient struct {
	summarizer
}

// newSeedExecutionJobsClient is the constructor of seedExecutionJobsClient.
func newSeedExecutionJobsClient(c seedExecutionsClient, executionId uuid.UUID) seedExecutionJobsClient {
	return seedExecutionJobsClient{
		summarizer: summarizer{
			client: newSubClient(c.client, "/"+executionId.String()+"/job"),
		},
	}
}

// seedRecordsClient is the struct that can get records and the summary of records from a seed.
type seedRecordsClient struct {
	summarizer
}

// newSeedRecordsClient is the constructor of seedRecordsClient.
func newSeedRecordsClient(sc seedsClient, seedId uuid.UUID) seedRecordsClient {
	client := newSubClient(sc.crud.client, "/"+seedId.String()+"/record")
	return seedRecordsClient{
		summarizer: summarizer{
			client: client,
		},
	}
}

// Get obtains a record based on the seed and record IDs.
// Since record IDs are not UUIDs, a new function was needed.
func (src seedRecordsClient) Get(id string) (gjson.Result, error) {
	return execute(src.client, http.MethodGet, "/"+id)
}

// GetAll obtains every record in the seed.
func (src seedRecordsClient) GetAll() ([]gjson.Result, error) {
	return executeWithPagination(src.client, http.MethodGet, "")
}

// seedSchedulesClient is the struct that performs the CRUD and cloning of seed schedules.
type seedSchedulesClient struct {
	crud
	cloner
	searcher
	enabler
}

// newSeedSchedulesClient is the constructor of an seedSchedulesClient.
func newSeedSchedulesClient(url, apiKey string) seedSchedulesClient {
	client := newClient(url+"/seed/schedule", apiKey)
	return seedSchedulesClient{
		crud: crud{
			getter{
				client: client,
			},
		},
		cloner: cloner{
			client: client,
		},
		enabler: enabler{
			client: client,
		},
		searcher: searcher{
			client: client,
		},
	}
}

// SeedExecutionClient can carry out every operation regarding seed executions.
// With its Getter embedded struct, it can obtain seed executions.
type seedExecutionsClient struct {
	getter
}

// GetLast5Executions gets the last five executions sorted by creation timestamp in a descending order and returns the array as a gjson.Result
func (src seedExecutionsClient) GetLast5Executions() (gjson.Result, error) {
	response, err := execute(src.client, http.MethodGet, "", WithQueryParameters(map[string][]string{"size": {"5"}, "sort": {"creationTimestamp,desc"}}))
	if err != nil {
		return gjson.Result{}, err
	}

	if !(response.Get("content").Exists()) {
		return gjson.Parse("[]"), nil
	}

	return response.Get("content"), nil
}

// newSeedExecutionsClient is the constructor of a seedExecutionClient.
func newSeedExecutionsClient(sc seedsClient, seedId uuid.UUID) seedExecutionsClient {
	return seedExecutionsClient{
		getter: getter{
			client: newSubClient(sc.crud.client, "/"+seedId.String()+"/execution"),
		},
	}
}

// Halt stops a seed execution based on the seedId and executionId.
// It cannot halt an execution if it is already in a state that does not allow it.
func (c seedExecutionsClient) Halt(executionId uuid.UUID) (gjson.Result, error) {
	return execute(c.client, http.MethodPost, "/"+executionId.String()+"/halt")
}

// Audit gets the audited changes from a seed execution. It returns an array with the stages the execution has completed.
func (c seedExecutionsClient) Audit(executionId uuid.UUID) ([]gjson.Result, error) {
	return executeWithPagination(c.client, http.MethodGet, "/"+executionId.String()+"/audit")
}

// Seed gets the seed configuration of the seed execution.
func (c seedExecutionsClient) Seed(executionId uuid.UUID) (gjson.Result, error) {
	return execute(c.client, http.MethodGet, "/"+executionId.String()+"/config/seed")
}

// Pipeline gets the pipeline's configuration.
func (c seedExecutionsClient) Pipeline(executionId uuid.UUID, pipelineId uuid.UUID) (gjson.Result, error) {
	return execute(c.client, http.MethodGet, "/"+executionId.String()+"/config/pipeline/"+pipelineId.String())
}

// Processor gets the configuration of a processor used in the pipeline of the seed.
func (c seedExecutionsClient) Processor(executionId uuid.UUID, processorId uuid.UUID) (gjson.Result, error) {
	return execute(c.client, http.MethodGet, "/"+executionId.String()+"/config/processor/"+processorId.String())
}

// Server gets the configuration of a server used by a processor of the seed.
func (c seedExecutionsClient) Server(executionId uuid.UUID, serverId uuid.UUID) (gjson.Result, error) {
	return execute(c.client, http.MethodGet, "/"+executionId.String()+"/config/server/"+serverId.String())
}

// Credential gets the configuration of a credential used by a server of the seed.
func (c seedExecutionsClient) Credential(executionId uuid.UUID, credentialId uuid.UUID) (gjson.Result, error) {
	return execute(c.client, http.MethodGet, "/"+executionId.String()+"/config/credential/"+credentialId.String())
}

// Records creates a seedExecutionsRecordClient.
func (c seedExecutionsClient) Records(executionId uuid.UUID) seedExecutionRecordsClient {
	return newSeedExecutionRecordsClient(c, executionId)
}

// Jobs creates a seedExecutionJobsClient.
func (c seedExecutionsClient) Jobs(executionId uuid.UUID) seedExecutionJobsClient {
	return newSeedExecutionJobsClient(c, executionId)
}

// RPS gets the records per second of a seed execution.
func (c seedExecutionsClient) RPS(executionId uuid.UUID) (gjson.Result, error) {
	return execute(c.client, http.MethodGet, "/"+executionId.String()+"/rps")
}

// DeleteExecution deletes the execution of the seed.
// It returns the the acknowledged message if it was deleted or an error if the request failed.
func (c seedExecutionsClient) Delete(executionId uuid.UUID) (gjson.Result, error) {
	return execute(c.client, http.MethodDelete, "/"+executionId.String())
}


// ingestionProcessorsClient is the struct that performs the CRUD and cloning of processors.
type ingestionProcessorsClient struct {
	crud
	cloner
	searcher
}

// newIngestionProcessorsClient is the constructor of a ingestionProcessorsClient.
func newIngestionProcessorsClient(url, apiKey string) ingestionProcessorsClient {
	client := newClient(url+"/processor", apiKey)
	return ingestionProcessorsClient{
		crud: crud{
			getter{
				client: client,
			},
		},
		cloner: cloner{
			client: client,
		},
		searcher: searcher{
			client: client,
		},
	}
}

// ingestionPipelinesClient is the struct that performs the CRUD and cloning of pipelines.
type ingestionPipelinesClient struct {
	crud
	cloner
	searcher
}

// newIngestionPipelinesClient is the constructor of an ingestionPipelinesClient.
func newIngestionPipelinesClient(url, apiKey string) ingestionPipelinesClient {
	client := newClient(url+"/pipeline", apiKey)
	return ingestionPipelinesClient{
		crud: crud{
			getter{
				client: client,
			},
		},
		cloner: cloner{
			client: client,
		},
		searcher: searcher{
			client: client,
		},
	}
}

// seedsClient is the struct that performs the CRUD and cloning of seeds.
type seedsClient struct {
	crud
	cloner
	searcher
}

// newSeedsClient is the constructor of seedsClient.
func newSeedsClient(url, apiKey string) seedsClient {
	client := newClient(url+"/seed", apiKey)
	return seedsClient{
		crud: crud{
			getter{
				client: client,
			},
		},
		cloner: cloner{
			client: client,
		},
		searcher: searcher{
			client: client,
		},
	}
}

// ScanType is used as an enum to easily represent the scanTypes for seeds.
type ScanType string

// The constants represent the respective scan type.
const (
	// ScanFull starts a complete ingestion.
	ScanFull ScanType = "FULL"
	// ScanIncremental starts an incremental ingestion.
	ScanIncremental ScanType = "INCREMENETAL"
)

// Start starts the execution of seed.
func (sc seedsClient) Start(id uuid.UUID, scan ScanType, executionProperties gjson.Result) (gjson.Result, error) {
	if !executionProperties.Exists() {
		return execute(sc.crud.client, http.MethodPost, "/"+id.String(), WithQueryParameters(map[string][]string{
			"scanType": {string(scan)},
		}))
	} else {
		return execute(sc.crud.client, http.MethodPost, "/"+id.String(), WithQueryParameters(map[string][]string{
			"scanType": {string(scan)},
		}), WithJSONBody(executionProperties.Raw))
	}
}

// Halt stops all the executions of a seed.
func (sc seedsClient) Halt(id uuid.UUID) ([]gjson.Result, error) {
	haltings, err := execute(sc.crud.client, http.MethodPost, "/"+id.String()+"/halt")
	if err != nil {
		return []gjson.Result(nil), err
	}

	return haltings.Array(), err
}

// Reset resets a seed.
// If the seed has no active executions, then the seed's metadata is reset and its records deleted.
func (sc seedsClient) Reset(id uuid.UUID) (gjson.Result, error) {
	return execute(sc.crud.client, http.MethodPost, "/"+id.String()+"/reset")
}

// DeleteExecutions deletes all executions from a seed.
// If the seed has active executions, then an error is thrown.
func (sc seedsClient) DeleteExecutions(id uuid.UUID) (gjson.Result, error) {
	return execute(sc.crud.client, http.MethodDelete, "/"+id.String()+"/execution")
}

// Records creates a new seedRecordsClient.
func (sc seedsClient) Records(seedId uuid.UUID) seedRecordsClient {
	return newSeedRecordsClient(sc, seedId)
}

// Executions creates a new seedExecutionsClient.
func (sc seedsClient) Executions(seedId uuid.UUID) seedExecutionsClient {
	return newSeedExecutionsClient(sc, seedId)
}

// ingestion is the struct that is used to interact with the Ingestion Component.
type ingestion struct {
	Url, ApiKey string
}

// Processors is used to create an ingestionProcessorsClient.
func (i ingestion) Processors() ingestionProcessorsClient {
	return newIngestionProcessorsClient(i.Url, i.ApiKey)
}

// Pipelines is used to create an ingestionPipelinesClient.
func (i ingestion) Pipelines() ingestionPipelinesClient {
	return newIngestionPipelinesClient(i.Url, i.ApiKey)
}

// Seeds is used to create a seedsClient.
func (i ingestion) Seeds() seedsClient {
	return newSeedsClient(i.Url, i.ApiKey)
}

// SeedSchedules creates a new newSeedSchedulesClient.
func (i ingestion) SeedSchedules() seedSchedulesClient {
	return newSeedSchedulesClient(i.Url, i.ApiKey)
}

// BackupRestore creates a backUpRestore struct.
func (i ingestion) BackupRestore() backupRestore {
	return backupRestore{
		client: newClient(i.Url, i.ApiKey),
	}
}

// StatusChecker creates a statusChecker with the Ingestion's URL and API Key.
func (i ingestion) StatusChecker() statusChecker {
	return statusChecker{
		client: newClient(i.Url[:len(i.Url)-3], i.ApiKey),
	}
}

// NewIngestion is the constructor of the ingestion struct.
// It adds a /v2 path to the URL in order to properly connect to Discovery.
func NewIngestion(url, apiKey string) ingestion {
	return ingestion{Url: strings.TrimRight(url, "/") + "/v2", ApiKey: apiKey}
}
