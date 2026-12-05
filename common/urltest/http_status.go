package urltest

import "fmt"

func validateHTTPStatus(statusCode int) error {
	if statusCode >= 200 && statusCode < 300 {
		return nil
	}
	return fmt.Errorf("unexpected HTTP status code %d", statusCode)
}
