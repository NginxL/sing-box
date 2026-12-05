package urltest

import (
	"fmt"
	"testing"
)

func TestValidateHTTPStatus(t *testing.T) {
	for _, test := range []struct {
		statusCode int
		wantValid  bool
	}{
		{statusCode: 199, wantValid: false},
		{statusCode: 200, wantValid: true},
		{statusCode: 204, wantValid: true},
		{statusCode: 299, wantValid: true},
		{statusCode: 300, wantValid: false},
		{statusCode: 401, wantValid: false},
		{statusCode: 403, wantValid: false},
		{statusCode: 503, wantValid: false},
	} {
		t.Run(fmt.Sprintf("status_%d", test.statusCode), func(t *testing.T) {
			err := validateHTTPStatus(test.statusCode)
			if test.wantValid && err != nil {
				t.Fatalf("status %d should be accepted: %v", test.statusCode, err)
			}
			if !test.wantValid && err == nil {
				t.Fatalf("status %d should be rejected", test.statusCode)
			}
		})
	}
}
