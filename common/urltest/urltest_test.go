package urltest

import "testing"

func TestSuccessfulStatusCode(t *testing.T) {
	tests := []struct {
		statusCode int
		want       bool
	}{
		{statusCode: 200, want: true},
		{statusCode: 204, want: true},
		{statusCode: 301, want: false},
		{statusCode: 401, want: false},
		{statusCode: 403, want: false},
		{statusCode: 503, want: false},
	}
	for _, test := range tests {
		if got := successfulStatusCode(test.statusCode); got != test.want {
			t.Errorf("successfulStatusCode(%d) = %v, want %v", test.statusCode, got, test.want)
		}
	}
}
