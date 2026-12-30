package app

import "testing"

func TestStripThink(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "closed block",
			in:   "<think>private reasoning</think>\nVisible answer",
			want: "Visible answer",
		},
		{
			name: "unclosed block",
			in:   "Visible prefix\n<think>private reasoning",
			want: "Visible prefix",
		},
		{
			name: "no block",
			in:   "Visible answer",
			want: "Visible answer",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := StripThink(tt.in); got != tt.want {
				t.Errorf("StripThink(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}
