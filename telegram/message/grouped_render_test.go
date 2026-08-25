package message

import (
	"strings"
	"testing"
	"time"

	im "github.com/fmotalleb/north_outage/models"

	"github.com/fmotalleb/north_outage/internal/template"
)

func renderGroups(t *testing.T, tmpl string, groups [][]im.Event) string {
	t.Helper()
	out, err := template.EvaluateTemplate(tmpl, map[string]any{"groups": groups})
	if err != nil {
		t.Fatalf("template eval failed: %v", err)
	}
	return out
}

func TestBatchedTemplatesRender(t *testing.T) {
	start := time.Date(2026, 8, 26, 16, 0, 0, 0, time.UTC)
	end := start.Add(6 * time.Hour)

	sameEnd := []im.Event{
		{City: "ساری", Address: "آدرس الف", Start: start, End: end},
		{City: "ساری", Address: "آدرس ب", Start: start, End: end},
	}
	differentEnd := append(append([]im.Event{}, sameEnd...), im.Event{
		City: "ساری", Address: "آدرس پ", Start: start, End: end.Add(time.Hour),
	})

	tests := []struct {
		name    string
		tmpl    string
		groups  [][]im.Event
		wantEnd bool // whether a per-item end line is expected
	}{
		{"notification_new/same-end", NotificationNew, [][]im.Event{sameEnd}, false},
		{"notification_new/mixed-end", NotificationNew, [][]im.Event{differentEnd}, true},
		{"events/same-end", Events, [][]im.Event{sameEnd}, false},
		{"events/mixed-end", Events, [][]im.Event{differentEnd}, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			out := renderGroups(t, tc.tmpl, tc.groups)
			t.Logf("rendered:\n%s", out)
			for _, addr := range []string{"آدرس الف", "آدرس ب"} {
				if !strings.Contains(out, addr) {
					t.Errorf("address %q missing in output:\n%s", addr, out)
				}
			}
			// "تا ساعت" appears in the header once when ends match; with a
			// mixed group it must also appear for the differing item.
			count := strings.Count(out, "تا ساعت")
			if tc.wantEnd && count < 2 {
				t.Errorf("expected outlier end line, got %d occurrences:\n%s", count, out)
			}
			if !tc.wantEnd && count != 1 {
				t.Errorf("end time should render exactly once (header), got %d:\n%s", count, out)
			}
		})
	}
}
