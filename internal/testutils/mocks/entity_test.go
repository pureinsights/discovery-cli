package mocks

import (
	"net/http"
	"testing"

	"github.com/google/uuid"
	discoveryPackage "github.com/pureinsights/discovery-cli/v2/discovery"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

// TestWorkingContentController_Count tests the WorkingContentController.Count() mock.
func TestWorkingContentController_Count(t *testing.T) {
	c := new(WorkingContentController)
	result, err := c.Count(gjson.Result{})

	require.NoError(t, err)
	assert.Equal(t, gjson.Parse(`{"total": 10}`), result)
}

// TestFailingContentController_Count tests the FailingContentController.Count() mock.
func TestFailingContentController_Count(t *testing.T) {
	c := new(FailingContentController)
	_, err := c.Count(gjson.Result{})

	require.Error(t, err)
	var discoveryErr discoveryPackage.Error
	require.ErrorAs(t, err, &discoveryErr)
	assert.Equal(t, http.StatusInternalServerError, discoveryErr.Status)
}

// TestWorkingEnabler_Enable tests the WorkingEnabler.Enable() mock.
func TestWorkingEnabler_Enable(t *testing.T) {
	c := new(WorkingEnabler)
	seedId, err := uuid.Parse("2acd0a61-852c-4f38-af2b-9c84e152873e")
	result, err := c.Enable(seedId)

	require.NoError(t, err)
	assert.Equal(t, gjson.Parse("{\n\t\t\"acknowledged\": true\n\t}"), result)
}

// TestWorkingEnabler_Disable tests the WorkingEnabler.Disable() mock.
func TestWorkingEnabler_Disable(t *testing.T) {
	c := new(WorkingEnabler)
	seedId, err := uuid.Parse("2acd0a61-852c-4f38-af2b-9c84e152873e")
	result, err := c.Disable(seedId)

	require.NoError(t, err)
	assert.Equal(t, gjson.Parse("{\n\t\t\"acknowledged\": true\n\t}"), result)
}

// TestFailingEnabler_Enable tests the FailingEnabler.Enable() mock.
func TestFailingEnabler_Enable(t *testing.T) {
	c := new(FailingEnabler)
	seedId, err := uuid.Parse("2acd0a61-852c-4f38-af2b-9c84e152873e")
	_, err = c.Enable(seedId)

	require.Error(t, err)
	var discoveryErr discoveryPackage.Error
	require.ErrorAs(t, err, &discoveryErr)
	assert.Equal(t, http.StatusBadRequest, discoveryErr.Status)
}

// TestFailingEnabler_Disable tests the FailingEnabler.Disable() mock.
func TestFailingEnabler_Disable(t *testing.T) {
	c := new(FailingEnabler)
	seedId, err := uuid.Parse("2acd0a61-852c-4f38-af2b-9c84e152873e")
	_, err = c.Disable(seedId)

	require.Error(t, err)
	var discoveryErr discoveryPackage.Error
	require.ErrorAs(t, err, &discoveryErr)
	assert.Equal(t, http.StatusBadRequest, discoveryErr.Status)
}

// TestWorkingSearchEnabler_Enable tests the WorkingSearchEnabler.Enable() mock.
func TestWorkingSearchEnabler_Enable(t *testing.T) {
	c := new(WorkingSearchEnabler)
	seedId, err := uuid.Parse("2acd0a61-852c-4f38-af2b-9c84e152873e")
	result, err := c.Enable(seedId)

	require.NoError(t, err)
	assert.Equal(t, gjson.Parse("{\n\t\t\"acknowledged\": true\n\t}"), result)
}

// TestWorkingSearchEnabler_Disable tests the WorkingSearchEnabler.Disable() mock.
func TestWorkingSearchEnabler_Disable(t *testing.T) {
	c := new(WorkingSearchEnabler)
	seedId, err := uuid.Parse("2acd0a61-852c-4f38-af2b-9c84e152873e")
	result, err := c.Disable(seedId)

	require.NoError(t, err)
	assert.Equal(t, gjson.Parse("{\n\t\t\"acknowledged\": true\n\t}"), result)
}

// TestWorkingSearchEnabler_SearchByName tests the WorkingSearchEnabler.SearchByName() mock.
func TestWorkingSearchEnabler_SearchByName(t *testing.T) {
	c := new(WorkingSearchEnabler)
	result, err := c.SearchByName("test")

	require.NoError(t, err)
	assert.Equal(t, gjson.Parse(`{
		"type": "mongo",
		"name": "MongoDB text processor",
		"labels": [],
		"active": true,
		"id": "5f125024-1e5e-4591-9fee-365dc20eeeed",
		"creationTimestamp": "2025-08-14T18:02:38Z",
		"lastUpdatedTimestamp": "2025-08-18T20:55:43Z"
	}`), result)
}

// TestWorkingSearchEnabler_Search tests the WorkingSearchEnabler.Search() mock.
func TestWorkingSearchEnabler_Search(t *testing.T) {
	c := new(WorkingSearchEnabler)
	result, err := c.Search(gjson.Result{})

	require.NoError(t, err)
	assert.Equal(t, gjson.Parse(`[]`).Array(), result)
}

// TestWorkingSearchEnabler_Get tests the WorkingSearchEnabler.Get() mock.
func TestWorkingSearchEnabler_Get(t *testing.T) {
	c := new(WorkingSearchEnabler)
	seedId, err := uuid.Parse("2acd0a61-852c-4f38-af2b-9c84e152873e")
	result, err := c.Get(seedId)

	require.NoError(t, err)
	assert.Equal(t, gjson.Parse("{\n\t\t\"type\": \"mongo\",\n\t\t\"name\": \"MongoDB text processor\",\n\t\t\"labels\": [],\n\t\t\"active\": true,\n\t\t\"id\": \"5f125024-1e5e-4591-9fee-365dc20eeeed\",\n\t\t\"creationTimestamp\": \"2025-08-14T18:02:38Z\",\n\t\t\"lastUpdatedTimestamp\": \"2025-08-18T20:55:43Z\"\n\t}"), result)
}

// TestWorkingSearchEnabler_GetAll tests the WorkingSearchEnabler.GetAll() mock.
func TestWorkingSearchEnabler_GetAll(t *testing.T) {
	c := new(WorkingSearchEnabler)
	result, err := c.GetAll()

	require.NoError(t, err)
	assert.Equal(t, gjson.Parse(`[]`).Array(), result)
}

// TestFailingSearchEnablerSearchFails_SearchByName tests the FailingSearchEnablerSearchFails.SearchByName() mock.
func TestFailingSearchEnablerSearchFails_SearchByName(t *testing.T) {
	c := new(FailingSearchEnablerSearchFails)
	_, err := c.SearchByName("test")

	require.Error(t, err)
	var discoveryErr discoveryPackage.Error
	require.ErrorAs(t, err, &discoveryErr)
	assert.Equal(t, http.StatusNotFound, discoveryErr.Status)
}

// TestFailingSearchEnablerSearchFails_Search tests the FailingSearchEnablerSearchFails.Search() mock.
func TestFailingSearchEnablerSearchFails_Search(t *testing.T) {
	c := new(FailingSearchEnablerSearchFails)
	result, err := c.Search(gjson.Result{})

	require.NoError(t, err)
	assert.Equal(t, gjson.Parse(`[]`).Array(), result)
}

// TestFailingSearchEnablerSearchFails_Get tests the FailingSearchEnablerSearchFails.Get() mock.
func TestFailingSearchEnablerSearchFails_Get(t *testing.T) {
	c := new(FailingSearchEnablerSearchFails)
	seedId, err := uuid.Parse("2acd0a61-852c-4f38-af2b-9c84e152873e")
	result, err := c.Get(seedId)

	require.NoError(t, err)
	assert.Equal(t, gjson.Result{}, result)
}

// TestFailingSearchEnablerSearchFails_GetAll tests the FailingSearchEnablerSearchFails.GetAll() mock.
func TestFailingSearchEnablerSearchFails_GetAll(t *testing.T) {
	c := new(FailingSearchEnablerSearchFails)
	result, err := c.GetAll()

	require.NoError(t, err)
	assert.Equal(t, gjson.Parse(`[]`).Array(), result)
}

// TestFailingSearchEnablerSearchFails_Enable tests the FailingSearchEnablerSearchFails.Enable() mock.
func TestFailingSearchEnablerSearchFails_Enable(t *testing.T) {
	c := new(FailingSearchEnablerSearchFails)
	seedId, err := uuid.Parse("2acd0a61-852c-4f38-af2b-9c84e152873e")
	_, err = c.Enable(seedId)

	require.Error(t, err)
	var discoveryErr discoveryPackage.Error
	require.ErrorAs(t, err, &discoveryErr)
	assert.Equal(t, http.StatusBadRequest, discoveryErr.Status)
}

// TestFailingSearchEnablerSearchFails_Disable tests the FailingSearchEnablerSearchFails.Disable() mock.
func TestFailingSearchEnablerSearchFails_Disable(t *testing.T) {
	c := new(FailingSearchEnablerSearchFails)
	seedId, err := uuid.Parse("2acd0a61-852c-4f38-af2b-9c84e152873e")
	_, err = c.Disable(seedId)

	require.Error(t, err)
	var discoveryErr discoveryPackage.Error
	require.ErrorAs(t, err, &discoveryErr)
	assert.Equal(t, http.StatusBadRequest, discoveryErr.Status)
}
