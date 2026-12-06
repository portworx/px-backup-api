package api

import (
	"testing"
	"time"

	"github.com/gogo/protobuf/jsonpb"
	"github.com/gogo/protobuf/proto"
	"github.com/gogo/protobuf/types"
)

// TestRetentionFieldsRoundTrip checks the PB-19737 fields: the mark on the backup and
// the parent edge in parent_snapshot_id, through the wire form and through jsonpb (the
// form the datastore keeps).
func TestRetentionFieldsRoundTrip(t *testing.T) {
	locked, err := types.TimestampProto(time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	in := &BackupInfo{
		RetentionNeededBy: "daily-7",
		Volumes: []*BackupInfo_Volume{
			{BackupId: "bkt/1-10", Retention: &BackupInfo_VolumeRetention{ParentSnapshotId: "Full", LockedUntil: locked}},
			{BackupId: "bkt/1-20-incr", Retention: &BackupInfo_VolumeRetention{ParentSnapshotId: "bkt/1-10"}},
		},
	}
	check := func(form string, out *BackupInfo) {
		t.Helper()
		if got := out.GetRetentionNeededBy(); got != "daily-7" {
			t.Fatalf("%s: retention_needed_by = %q", form, got)
		}
		if got := out.GetVolumes()[0].GetRetention().GetParentSnapshotId(); got != "Full" {
			t.Fatalf("%s: parent_snapshot_id = %q", form, got)
		}
		if !out.GetVolumes()[0].GetRetention().GetLockedUntil().Equal(locked) {
			t.Fatalf("%s: locked_until = %v", form, out.GetVolumes()[0].GetRetention().GetLockedUntil())
		}
		if got := out.GetVolumes()[1].GetRetention().GetParentSnapshotId(); got != "bkt/1-10" {
			t.Fatalf("%s: parent_snapshot_id = %q", form, got)
		}
	}

	raw, err := proto.Marshal(in)
	if err != nil {
		t.Fatal(err)
	}
	wire := &BackupInfo{}
	if err := proto.Unmarshal(raw, wire); err != nil {
		t.Fatal(err)
	}
	check("wire", wire)

	js, err := (&jsonpb.Marshaler{}).MarshalToString(in)
	if err != nil {
		t.Fatal(err)
	}
	fromJSON := &BackupInfo{}
	if err := jsonpb.UnmarshalString(js, fromJSON); err != nil {
		t.Fatal(err)
	}
	check("jsonpb", fromJSON)
}
