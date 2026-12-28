package resource

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type sampleItem struct {
	id   int
	name string
}

type sampleItemResource struct {
	Base

	Id   int    `json:"id"`
	Name string `json:"name"`
}

type samplePageResource struct {
	Base

	Items   *Collection[*sampleItemResource] `json:"items"`
	Primary *sampleItemResource              `json:"primary"`
}

func newSampleItemResource(item *sampleItem) *sampleItemResource {
	return &sampleItemResource{
		Id:   item.id,
		Name: item.name,
	}
}

func TestCollectionMarshalsEmptyAndNested(t *testing.T) {
	var nilItems []*sampleItem

	encodedEmpty, err := json.Marshal(Map(nilItems, newSampleItemResource))
	require.NoError(t, err)
	assert.JSONEq(t, `[]`, string(encodedEmpty))

	encodedNilCol, err := json.Marshal(NewCollection[*sampleItemResource](nil))
	require.NoError(t, err)
	assert.JSONEq(t, `[]`, string(encodedNilCol))

	page := &samplePageResource{
		Items:   Map([]*sampleItem{{id: 1, name: "alpha"}}, newSampleItemResource),
		Primary: MapIfNotNil(nil, newSampleItemResource),
	}

	encodedPage, err := json.Marshal(page)
	require.NoError(t, err)
	assert.JSONEq(t, `{"items":[{"id":1,"name":"alpha"}],"primary":null}`, string(encodedPage))

	primary := MapIfNotNil(&sampleItem{id: 2, name: "beta"}, newSampleItemResource)
	require.NotNil(t, primary)
	assert.Equal(t, 2, primary.Id)
	assert.Equal(t, "beta", primary.Name)
}

func TestDateTimeFormatHelpers(t *testing.T) {
	tz := time.FixedZone("UTC+3", 3*3600)
	ts := time.Date(2026, 12, 28, 15, 30, 45, 123456000, tz)

	assert.Equal(t, "2026-12-28 12:30:45", FormatDateTime(&ts))
	assert.Equal(t, "", FormatDateTime(nil))

	formatted := FormatNullableDateTime(&ts)
	require.NotNil(t, formatted)
	assert.Equal(t, "2026-12-28 12:30:45", *formatted)
	assert.Nil(t, FormatNullableDateTime(nil))

	assert.Equal(t, "2026-12-28 12:30:45.123456", FormatDateTimeMicro(&ts))
	assert.Equal(t, "", FormatDateTimeMicro(nil))
}
