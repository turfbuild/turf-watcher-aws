package trail

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/aws/aws-sdk-go-v2/aws/retry"
	"github.com/aws/smithy-go"
)

// ErrorKind says why a region is not being read, or is not current.
type ErrorKind string

const (
	// Denied: AWS refused the caller, or the region is not enabled.
	Denied ErrorKind = "denied"
	// Throttled: something else in the account uses the same quota.
	Throttled ErrorKind = "throttled"
	// Other: any other failure, such as the network.
	Other ErrorKind = "other"
	// Behind: requests succeed, but some of the history is still unread. This
	// is also a region's state until its first read is done.
	Behind ErrorKind = "behind"
	// NotTailed: the region is not in the tail's set.
	NotTailed ErrorKind = "not tailed"
)

// RegionError is the state of a region that is not being read or not current.
type RegionError struct {
	Region string
	Kind   ErrorKind
	// Err is the request's failure, for the kinds that have one.
	Err error
}

func (e *RegionError) Error() string {
	if e.Err == nil {
		return fmt.Sprintf("region %s: %s", e.Region, e.Kind)
	}
	return fmt.Sprintf("region %s: %s: %v", e.Region, e.Kind, e.Err)
}

func (e *RegionError) Unwrap() error { return e.Err }

// deniedCodes are refusals that a retry does not fix. In a region that is not
// enabled, valid credentials answer UnrecognizedClientException.
var deniedCodes = map[string]bool{
	"AccessDenied":                   true,
	"AccessDeniedException":          true,
	"AuthFailure":                    true,
	"InvalidClientTokenId":           true,
	"NotAuthorized":                  true,
	"OperationNotPermittedException": true,
	"OptInRequired":                  true,
	"SubscriptionRequiredException":  true,
	"UnauthorizedOperation":          true,
	"UnrecognizedClientException":    true,
}

func classify(err error) ErrorKind {
	var api smithy.APIError
	if errors.As(err, &api) {
		if deniedCodes[api.ErrorCode()] {
			return Denied
		}
		if _, ok := retry.DefaultThrottleErrorCodes[api.ErrorCode()]; ok {
			return Throttled
		}
	}
	var status interface{ HTTPStatusCode() int }
	if errors.As(err, &status) && status.HTTPStatusCode() == http.StatusTooManyRequests {
		return Throttled
	}
	return Other
}

// isExpiredToken reports whether a page token stopped being valid.
func isExpiredToken(err error) bool {
	var api smithy.APIError
	return errors.As(err, &api) && api.ErrorCode() == "InvalidNextTokenException"
}
