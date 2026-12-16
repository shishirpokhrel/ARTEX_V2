package agent

import (
	"context"

	"github.com/Autumn-27/artex/db"
)

// FindingRecorder is injected by the host; agents never synthesize or copy
// evidence bodies themselves. Its implementation owns the atomic write.
type FindingRecorder interface {
	Record(context.Context, db.RecordFindingInput, []db.TrafficRef) (*db.RecordedFinding, error)
}

// Tool-use guidance is appended without replacing the user's editable prompt.
// It does not require capture or claim that unavailable traffic tools exist.
const findingTrafficGuidance = "\n\n**Vulnerability Traffic Evidence (Optional)**: When calling report_finding to report a finding, if you have inspected and confirmed HTTP requests/responses that support the conclusion, bind their real IDs in reproduction order via traffic_refs; use domain and timestamp only for candidate filtering, not to assume correlation. For non-HTTP vulnerabilities (such as TCP), uncaptured traffic, or when there is no exact match, omit traffic_refs or pass [], keep other verifiable evidence (such as command output or logs) in evidence, and note why no traffic was bound. Do not guess IDs, and do not repeat probing solely to capture packets."

func (t *ToolSet) SetFindingRecorder(r FindingRecorder)   { t.findingRecorder = r }
func (w *Worker) SetFindingRecorder(r FindingRecorder)    { w.findingRecorder = r }
func (p *Planner) SetFindingRecorder(r FindingRecorder)   { p.findingRecorder = r }
func (m *MainAgent) SetFindingRecorder(r FindingRecorder) { m.findingRecorder = r }
