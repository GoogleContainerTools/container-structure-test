package drivers

import (
	"reflect"
	"testing"
)

func TestConvertSliceToMap(t *testing.T) {
	tests := []struct {
		name  string
		slice []string
		want  map[string]string
	}{
		{
			name:  "key value pairs",
			slice: []string{"PATH=/usr/bin:/bin", "HOME=/root"},
			want:  map[string]string{"PATH": "/usr/bin:/bin", "HOME": "/root"},
		},
		{
			name:  "value containing equals sign",
			slice: []string{"OPTS=a=b"},
			want:  map[string]string{"OPTS": "a=b"},
		},
		{
			name:  "empty value",
			slice: []string{"EMPTY="},
			want:  map[string]string{"EMPTY": ""},
		},
		{
			// Regression test for #280: Docker reports a variable
			// started with `-e EMPTY` (unset or empty) as a bare
			// name with no "=", which used to panic.
			name:  "bare name with no value",
			slice: []string{"EMPTY", "PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin"},
			want: map[string]string{
				"EMPTY": "",
				"PATH":  "/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin",
			},
		},
		{
			name:  "empty entry is skipped",
			slice: []string{"", "A=1"},
			want:  map[string]string{"A": "1"},
		},
		{
			name:  "no entries",
			slice: nil,
			want:  map[string]string{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := convertSliceToMap(tt.slice); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("convertSliceToMap(%q) = %v, want %v", tt.slice, got, tt.want)
			}
		})
	}
}
