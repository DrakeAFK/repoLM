package patterns

import "testing"

func TestMatch(t *testing.T) {
	tests := []struct {
		pattern string
		path    string
		want    bool
	}{
		{pattern: "*.go", path: "cmd/main.go", want: true},
		{pattern: "cmd/*.go", path: "cmd/main.go", want: true},
		{pattern: "cmd/*.go", path: "cmd/nested/main.go", want: false},
		{pattern: "cmd/**/*.go", path: "cmd/nested/main.go", want: true},
		{pattern: "vendor/", path: "vendor/pkg/a.go", want: true},
	}

	for _, tt := range tests {
		if got := Match(tt.pattern, tt.path); got != tt.want {
			t.Fatalf("Match(%q, %q) = %v, want %v", tt.pattern, tt.path, got, tt.want)
		}
	}
}
