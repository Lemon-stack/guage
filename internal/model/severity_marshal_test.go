package model_test

import (
	"testing"

	"github.com/posture-sec/guage/internal/model"
)

func TestSeverityMarshalJSONBoundaries(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name     string
		severity model.Severity
		want     string
		wantErr  bool
	}{
		{"info", model.SevInfo, `"info"`, false},
		{"warn", model.SevWarn, `"warn"`, false},
		{"high", model.SevHigh, `"high"`, false},
		{"below info", model.Severity(-1), "", true},
		{"above high", model.Severity(3), "", true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			data, err := tt.severity.MarshalJSON()
			if tt.wantErr {
				if err == nil {
					t.Fatalf("Severity(%d).MarshalJSON() = %s, want error", int(tt.severity), data)
				}
				if data != nil {
					t.Fatalf("Severity(%d).MarshalJSON() returned %q with an error", int(tt.severity), data)
				}
				return
			}
			if err != nil {
				t.Fatalf("Severity(%d).MarshalJSON() error: %v", int(tt.severity), err)
			}
			if string(data) != tt.want {
				t.Fatalf("Severity(%d).MarshalJSON() = %s, want %s", int(tt.severity), data, tt.want)
			}
		})
	}
}
