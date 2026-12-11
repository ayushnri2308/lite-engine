// Copyright 2026 Harness Inc. All rights reserved.
// Use of this source code is governed by the Polyform License
// that can be found in the LICENSE file.

package runtime

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/harness/lite-engine/engine"
	"github.com/harness/lite-engine/engine/spec"
	"github.com/harness/lite-engine/pipeline"
	"github.com/harness/ti-client/types"
	"github.com/sirupsen/logrus"
)

const coverageTelemetryEnv = "HARNESS_COVERAGE_TELEMETRY_FILE"

// coverageTelemetryMarker matches the JSON written by `coverage upload` in
// hcli and the harness CLI.
type coverageTelemetryMarker struct {
	Uploaded    bool   `json:"uploaded"`
	ReportCount int    `json:"report_count"`
	UploadedAt  int64  `json:"uploaded_at"`
	Provider    string `json:"provider"`
	Owner       string `json:"owner"`
	Identifier  string `json:"identifier"`
	Commit      string `json:"commit"`
}

// setCoverageTelemetryEnv points the step at a per-step marker file and
// returns its path for fillCoverageTelemetry.
func setCoverageTelemetryEnv(step *spec.Step, stepID string) string {
	path := fmt.Sprintf("%s/%s-coverage-telemetry.json", pipeline.GetSharedVolPath(), stepID)
	_ = os.Remove(path)
	step.Envs[coverageTelemetryEnv] = engine.PathConverter(path)
	return path
}

// fillCoverageTelemetry lifts the marker, if the step wrote one, into
// telemetryData and deletes it. Missing or malformed markers are ignored.
func fillCoverageTelemetry(path string, telemetryData *types.TelemetryData) {
	if telemetryData == nil {
		return
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if !os.IsNotExist(err) {
			logrus.WithError(err).WithField("path", path).Warnln("failed to read coverage telemetry marker")
		}
		return
	}
	_ = os.Remove(path)

	var m coverageTelemetryMarker
	if err := json.Unmarshal(data, &m); err != nil {
		logrus.WithError(err).WithField("path", path).Warnln("failed to parse coverage telemetry marker")
		return
	}
	if !m.Uploaded && m.ReportCount < 1 {
		return
	}
	telemetryData.CoverageMetaData = types.CoverageMetaData{
		Uploaded:    true,
		ReportCount: m.ReportCount,
		UploadedAt:  m.UploadedAt,
		Provider:    m.Provider,
		Owner:       m.Owner,
		Identifier:  m.Identifier,
		Commit:      m.Commit,
	}
}
