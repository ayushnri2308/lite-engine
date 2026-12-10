// Copyright 2026 Harness Inc. All rights reserved.
// Use of this source code is governed by the Polyform License
// that can be found in the LICENSE file.

package runtime

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/harness/ti-client/types"
)

func TestFillCoverageTelemetry(t *testing.T) {
	dir := t.TempDir()
	write := func(name, body string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}

	td := &types.TelemetryData{}
	fillCoverageTelemetry(filepath.Join(dir, "missing.json"), td)
	fillCoverageTelemetry(write("bad.json", "{"), td)
	fillCoverageTelemetry(write("empty.json", `{"uploaded":false,"report_count":0}`), td)
	if td.CoverageMetaData != (types.CoverageMetaData{}) {
		t.Fatalf("unexpected coverage data %+v", td.CoverageMetaData)
	}

	p := write("ok.json", `{"uploaded":true,"report_count":3,"uploaded_at":42,"provider":"github","owner":"o","identifier":"r","commit":"abc"}`)
	fillCoverageTelemetry(p, td)
	want := types.CoverageMetaData{Uploaded: true, ReportCount: 3, UploadedAt: 42, Provider: "github", Owner: "o", Identifier: "r", Commit: "abc"}
	if td.CoverageMetaData != want {
		t.Fatalf("got %+v, want %+v", td.CoverageMetaData, want)
	}
	if _, err := os.Stat(p); !os.IsNotExist(err) {
		t.Fatal("marker not removed")
	}
}
