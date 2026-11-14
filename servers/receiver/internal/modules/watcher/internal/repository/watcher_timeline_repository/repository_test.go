package watcher_timeline_repository

import (
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/bson"
)

func TestBucketDatesKeepTheirStoredFormat(t *testing.T) {
	at := time.Date(2026, 11, 14, 10, 30, 0, 123456789, time.FixedZone("local", 7200))
	documents := bucketDocuments([]Bucket{{
		At:       at,
		Count:    2,
		DurCount: 1,
		DurSum:   2.5,
		DurMax:   2.5,
		Groups: []Group{
			{ServiceId: 1, TraceId: "finished", TraceLoggedAt: at, Tags: []string{}},
			{ServiceId: 1, TraceId: "running", Tags: []string{}},
		},
	}})

	encoded, err := bson.Marshal(documents[0])

	if err != nil {
		t.Fatal(err)
	}

	raw := bson.Raw(encoded)

	if value, ok := raw.Lookup("t").DateTimeOK(); !ok || value != at.UnixMilli() {
		t.Fatalf("bucket date is not a BSON datetime in milliseconds: %v", raw.Lookup("t"))
	}

	groups, err := raw.Lookup("g").Array().Values()

	if err != nil || len(groups) != 2 {
		t.Fatalf("unexpected groups: %v, %v", groups, err)
	}

	if value, ok := groups[0].Document().Lookup("tlat").DateTimeOK(); !ok || value != at.UnixMilli() {
		t.Fatal("finished trace date changed")
	}

	if _, err := groups[1].Document().LookupErr("tlat"); err == nil {
		t.Fatal("unfinished trace must omit its date")
	}

	if raw.Lookup("c").Int32() != 2 || raw.Lookup("dSum").Double() != 2.5 {
		t.Fatal("bucket counts changed")
	}
}
