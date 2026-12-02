package seeds

import (
	"bytes"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	discoveryPackage "github.com/pureinsights/discovery-cli/v2/discovery"
	"github.com/pureinsights/discovery-cli/v2/internal/cli"
	"github.com/pureinsights/discovery-cli/v2/internal/iostreams"
	"github.com/pureinsights/discovery-cli/v2/internal/testutils"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

// TestNewResetCommand tests the NewResetCommand() function.
func TestNewResetCommand(t *testing.T) {
	tests := []struct {
		name      string
		url       bool
		apiKey    string
		outGolden string
		errGolden string
		outBytes  []byte
		errBytes  []byte
		responses map[string]testutils.MockResponse
		err       error
	}{
		// Working case
		{
			name:      "Reset works when there are no execution",
			url:       true,
			apiKey:    "apiKey123",
			outGolden: "NewResetCommand_Out_NoActiveExecutions",
			errGolden: "NewResetCommand_Err_NoActiveExecutions",
			outBytes:  testutils.Read(t, "NewResetCommand_Out_NoActiveExecutions"),
			errBytes:  []byte(nil),
			responses: map[string]testutils.MockResponse{
				"POST:/v2/seed/search": {
					StatusCode: http.StatusOK,
					Body: `{
						"content": [
							{
							"source": {
								"type": "mongo",
								"name": "MongoDB seed",
								"labels": [],
								"active": true,
								"id": "9ababe08-0b74-4672-bb7c-e7a8227d6d4c",
								"creationTimestamp": "2025-08-14T18:02:11Z",
								"lastUpdatedTimestamp": "2025-08-14T18:02:11Z",
								"seed": "mongo-seed"
							},
							"highlight": {},
							"singestion": 0.15534057
							}
						],
						"pageable": {
							"page": 0,
							"size": 25,
							"sort": []
						},
						"totalSize": 13,
						"totalPages": 1,
						"empty": false,
						"size": 25,
						"offset": 0,
						"numberOfElements": 13,
						"pageNumber": 0
					}`,
					ContentType: "application/json",
					Assertions: func(t *testing.T, r *http.Request) {
						assert.Equal(t, http.MethodPost, r.Method)
						assert.Equal(t, "/v2/seed/search", r.URL.Path)
					},
				},
				"GET:/v2/seed/9ababe08-0b74-4672-bb7c-e7a8227d6d4c": {
					StatusCode: http.StatusOK,
					Body: `{
						"type": "mongo",
						"name": "MongoDB seed",
						"labels": [],
						"active": true,
						"id": "9ababe08-0b74-4672-bb7c-e7a8227d6d4c",
						"creationTimestamp": "2025-10-17T22:37:53Z",
						"lastUpdatedTimestamp": "2025-10-17T22:37:53Z"
					}`,
					ContentType: "application/json",
					Assertions: func(t *testing.T, r *http.Request) {
						assert.Equal(t, http.MethodGet, r.Method)
						assert.Equal(t, "/v2/seed/9ababe08-0b74-4672-bb7c-e7a8227d6d4c", r.URL.Path)
					},
				},
				"POST:/v2/seed/9ababe08-0b74-4672-bb7c-e7a8227d6d4c/reset": {
					StatusCode:  http.StatusOK,
					Body:        `{"acknowledged":true}`,
					ContentType: "application/json",
					Assertions: func(t *testing.T, r *http.Request) {
						assert.Equal(t, http.MethodPost, r.Method)
						assert.Equal(t, "/v2/seed/9ababe08-0b74-4672-bb7c-e7a8227d6d4c/reset", r.URL.Path)
						assert.Equal(t, "apiKey123", r.Header.Get("X-API-Key"))
					},
				},
			},
			err: nil,
		},
		// Error case
		{
			name:      "Reset does not work when there is an execution",
			url:       true,
			apiKey:    "apiKey123",
			outGolden: "NewResetCommand_Out_YesExecution",
			errGolden: "NewResetCommand_Err_YesExecution",
			outBytes:  []byte(nil),
			errBytes:  testutils.Read(t, "NewResetCommand_Err_YesExecution"),
			responses: map[string]testutils.MockResponse{
				"POST:/v2/seed/search": {
					StatusCode: http.StatusOK,
					Body: `{
			"content": [
				{
				"source": {
					"type": "mongo",
					"name": "MongoDB seed",
					"labels": [],
					"active": true,
					"id": "9ababe08-0b74-4672-bb7c-e7a8227d6d4c",
					"creationTimestamp": "2025-08-14T18:02:11Z",
					"lastUpdatedTimestamp": "2025-08-14T18:02:11Z",
					"seed": "mongo-seed"
				},
				"highlight": {},
				"singestion": 0.15534057
				}
			],
			"pageable": {
				"page": 0,
				"size": 25,
				"sort": []
			},
			"totalSize": 13,
			"totalPages": 1,
			"empty": false,
			"size": 25,
			"offset": 0,
			"numberOfElements": 13,
			"pageNumber": 0
			}`,
					ContentType: "application/json",
					Assertions: func(t *testing.T, r *http.Request) {
						assert.Equal(t, http.MethodPost, r.Method)
						assert.Equal(t, "/v2/seed/search", r.URL.Path)
						assert.Equal(t, "apiKey123", r.Header.Get("X-API-Key"))
					},
				},
				"GET:/v2/seed/9ababe08-0b74-4672-bb7c-e7a8227d6d4c": {
					StatusCode: http.StatusOK,
					Body: `{
					"type": "mongo",
					"name": "MongoDB seed",
					"labels": [],
					"active": true,
					"id": "9ababe08-0b74-4672-bb7c-e7a8227d6d4c",
					"creationTimestamp": "2025-10-17T22:37:53Z",
					"lastUpdatedTimestamp": "2025-10-17T22:37:53Z"
				}`,
					ContentType: "application/json",
					Assertions: func(t *testing.T, r *http.Request) {
						assert.Equal(t, http.MethodGet, r.Method)
						assert.Equal(t, "/v2/seed/9ababe08-0b74-4672-bb7c-e7a8227d6d4c", r.URL.Path)
						assert.Equal(t, "apiKey123", r.Header.Get("X-API-Key"))
					},
				},
				"POST:/v2/seed/9ababe08-0b74-4672-bb7c-e7a8227d6d4c/reset": {
					StatusCode:  http.StatusConflict,
					Body:        `{"status":409,"code":4001,"messages":["Can not reset the seed '9ababe08-0b74-4672-bb7c-e7a8227d6d4c' because it has active executions."],"timestamp":"2025-11-05T21:22:43.927371900Z"}`,
					ContentType: "application/json",
					Assertions: func(t *testing.T, r *http.Request) {
						assert.Equal(t, http.MethodPost, r.Method)
						assert.Equal(t, "/v2/seed/9ababe08-0b74-4672-bb7c-e7a8227d6d4c/reset", r.URL.Path)
						assert.Equal(t, "apiKey123", r.Header.Get("X-API-Key"))
					},
				},
			},
			err: cli.NewErrorWithCause(cli.ErrorExitCode, discoveryPackage.Error{Status: http.StatusConflict, Body: gjson.Parse(`{"status":409,"code":4001,"messages":["Can not reset the seed '9ababe08-0b74-4672-bb7c-e7a8227d6d4c' because it has active executions."],"timestamp":"2025-11-05T21:22:43.927371900Z"}`)}, "Could not reset seed metadata for seed with id \"9ababe08-0b74-4672-bb7c-e7a8227d6d4c\""),
		},
		{
			name:      "No URL",
			outGolden: "NewResetCommand_Out_NoURL",
			errGolden: "NewResetCommand_Err_NoURL",
			outBytes:  []byte(nil),
			errBytes:  testutils.Read(t, "NewResetCommand_Err_NoURL"),
			url:       false,
			apiKey:    "apiKey123",
			err:       cli.NewError(cli.ErrorExitCode, "The Discovery Ingestion URL is missing for profile \"default\".\nTo set the URL for the Discovery Ingestion API, run any of the following commands:\n      discovery config  --profile \"default\"\n      discovery ingestion config --profile \"default\""),
		},
		{
			name:      "Reset fails because seed was not found",
			url:       true,
			apiKey:    "apiKey123",
			outGolden: "NewResetCommand_Out_SeedNotFound",
			errGolden: "NewResetCommand_Err_SeedNotFound",
			outBytes:  []byte(nil),
			errBytes:  testutils.Read(t, "NewResetCommand_Err_ErrorSeedNotFound"),
			responses: map[string]testutils.MockResponse{
				"POST:/v2/seed/search": {
					StatusCode: http.StatusNotFound,
					Body: `{
					"status": 404,
					"code": 1003,
					"messages": [
						"Entity not found: 9ababe08-0b74-4672-bb7c-e7a8227d6d4d"
					],
					"timestamp": "2025-10-29T23:12:08.002244700Z"
					}`,
					ContentType: "application/json",
					Assertions: func(t *testing.T, r *http.Request) {
						assert.Equal(t, http.MethodPost, r.Method)
						assert.Equal(t, "/v2/seed/search", r.URL.Path)
						assert.Equal(t, "apiKey123", r.Header.Get("X-API-Key"))
					},
				},
			},
			err: cli.NewErrorWithCause(cli.ErrorExitCode, discoveryPackage.Error{Status: http.StatusNotFound, Body: gjson.Parse(`{
					"status": 404,
					"code": 1003,
					"messages": [
						"Entity not found: 9ababe08-0b74-4672-bb7c-e7a8227d6d4d"
					],
					"timestamp": "2025-10-29T23:12:08.002244700Z"
					}`)}, "Could not get seed ID to reset metadata."),
		},
		{
			name:      "Printing JSON Object fails",
			outGolden: "NewResetCommand_Out_PrintJSONFails",
			errGolden: "NewResetCommand_Err_PrintJSONFails",
			outBytes:  []byte(nil),
			errBytes:  testutils.Read(t, "NewResetCommand_Err_PrintJSONFails"),
			url:       true,
			apiKey:    "apiKey123",
			responses: map[string]testutils.MockResponse{
				"POST:/v2/seed/search": {
					StatusCode: http.StatusOK,
					Body: `{
						"content": [
							{
							"source": {
								"type": "mongo",
								"name": "MongoDB seed",
								"labels": [],
								"active": true,
								"id": "9ababe08-0b74-4672-bb7c-e7a8227d6d4c",
								"creationTimestamp": "2025-08-14T18:02:11Z",
								"lastUpdatedTimestamp": "2025-08-14T18:02:11Z",
								"seed": "mongo-seed"
							},
							"highlight": {},
							"singestion": 0.15534057
							}
						],
						"pageable": {
							"page": 0,
							"size": 25,
							"sort": []
						},
						"totalSize": 13,
						"totalPages": 1,
						"empty": false,
						"size": 25,
						"offset": 0,
						"numberOfElements": 13,
						"pageNumber": 0
					}`,
					ContentType: "application/json",
					Assertions: func(t *testing.T, r *http.Request) {
						assert.Equal(t, http.MethodPost, r.Method)
						assert.Equal(t, "/v2/seed/search", r.URL.Path)
						assert.Equal(t, "apiKey123", r.Header.Get("X-API-Key"))
					},
				},
				"GET:/v2/seed/9ababe08-0b74-4672-bb7c-e7a8227d6d4c": {
					StatusCode: http.StatusOK,
					Body: `{
					"type": "mongo",
					"name": "MongoDB seed",
					"labels": [],
					"active": true,
					"id": "9ababe08-0b74-4672-bb7c-e7a8227d6d4c",
					"creationTimestamp": "2025-10-17T22:37:53Z",
					"lastUpdatedTimestamp": "2025-10-17T22:37:53Z"
				}`,
					ContentType: "application/json",
					Assertions: func(t *testing.T, r *http.Request) {
						assert.Equal(t, http.MethodGet, r.Method)
						assert.Equal(t, "/v2/seed/9ababe08-0b74-4672-bb7c-e7a8227d6d4c", r.URL.Path)
						assert.Equal(t, "apiKey123", r.Header.Get("X-API-Key"))
					},
				},
				"POST:/v2/seed/9ababe08-0b74-4672-bb7c-e7a8227d6d4c/reset": {
					StatusCode:  http.StatusOK,
					Body:        `{"acknowledged:true}`,
					ContentType: "application/json",
					Assertions: func(t *testing.T, r *http.Request) {
						assert.Equal(t, http.MethodPost, r.Method)
						assert.Equal(t, "/v2/seed/9ababe08-0b74-4672-bb7c-e7a8227d6d4c/reset", r.URL.Path)
						assert.Equal(t, "apiKey123", r.Header.Get("X-API-Key"))
					},
				},
			},
			err: cli.NewErrorWithCause(cli.ErrorExitCode, errors.New("unexpected end of JSON input"), "Could not print JSON object"),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(testutils.HttpMultiResponseHandler(t, tc.responses))

			defer srv.Close()

			in := strings.NewReader("")
			out := &bytes.Buffer{}

			errBuf := &bytes.Buffer{}
			ios := iostreams.IOStreams{
				In:  in,
				Out: out,
				Err: errBuf,
			}

			vpr := viper.New()
			vpr.Set("profile", "default")
			vpr.Set("output", "pretty-json")
			if tc.url {
				vpr.Set("default.ingestion_url", srv.URL)
			}
			if tc.apiKey != "" {
				vpr.Set("default.ingestion_key", tc.apiKey)
			}

			d := cli.NewDiscovery(&ios, vpr, t.TempDir())

			resetCmd := NewResetCommand(d)

			resetCmd.SilenceUsage = true
			resetCmd.SetIn(ios.In)
			resetCmd.SetOut(ios.Out)
			resetCmd.SetErr(ios.Err)

			resetCmd.PersistentFlags().StringP(
				"profile",
				"p",
				d.Config().GetString("profile"),
				"configuration profile to use",
			)

			args := []string{"MongoDB seed"}
			resetCmd.SetArgs(args)

			err := resetCmd.Execute()
			if tc.err != nil {
				var errStruct cli.Error
				require.ErrorAs(t, err, &errStruct)
				assert.EqualError(t, err, tc.err.Error())
				testutils.CompareBytes(t, tc.errGolden, tc.errBytes, errBuf.Bytes())
			} else {
				require.NoError(t, err)
			}

			if tc.outBytes != nil {
				testutils.CompareBytes(t, tc.outGolden, tc.outBytes, out.Bytes())
			}
		})
	}
}

// TestNewResetCommand_NoProfileFlag tests the NewResetCommand when the profile flag was not defined.
func TestNewResetCommand_NoProfileFlag(t *testing.T) {
	in := strings.NewReader("")
	out := &bytes.Buffer{}

	errBuf := &bytes.Buffer{}
	ios := iostreams.IOStreams{
		In:  in,
		Out: out,
		Err: errBuf,
	}

	vpr := viper.New()
	vpr.Set("profile", "default")
	vpr.Set("output", "pretty-json")

	vpr.Set("default.ingestion_url", "test")
	vpr.Set("default.ingestion_key", "test")

	d := cli.NewDiscovery(&ios, vpr, t.TempDir())

	resetCmd := NewResetCommand(d)

	resetCmd.SetIn(ios.In)
	resetCmd.SetOut(ios.Out)
	resetCmd.SetErr(ios.Err)

	resetCmd.SetArgs([]string{"MongoDB seed"})

	err := resetCmd.Execute()
	require.Error(t, err)
	assert.EqualError(t, err, cli.NewErrorWithCause(cli.ErrorExitCode, errors.New("flag accessed but not defined: profile"), "Could not get the profile").Error())

	testutils.CompareBytes(t, "NewResetCommand_Out_NoProfile", testutils.Read(t, "NewResetCommand_Out_NoProfile"), out.Bytes())
	testutils.CompareBytes(t, "NewResetCommand_Err_NoProfile", testutils.Read(t, "NewResetCommand_Err_NoProfile"), errBuf.Bytes())
}
