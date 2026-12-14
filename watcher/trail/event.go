package trail

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"time"

	"github.com/turfbuild/turf-watcher-aws/watcher/match"
)

// Event is one successful write that CloudTrail recorded. It keeps what
// matching and reporting need and nothing else of the record.
type Event struct {
	ID string
	// Time is when the call was made. CloudTrail records whole seconds.
	Time time.Time
	// Source and Name are the call, such as lambda.amazonaws.com and
	// UpdateFunctionConfiguration20150331v2.
	Source, Name string
	Caller       Caller
	// Event has the account, the region and the values to match. The values
	// come from the call's bodies: drop the event once it is matched, and log
	// nothing from them. They print as a count.
	match.Event
}

// LogValue leaves the values out.
func (e Event) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("id", e.ID),
		slog.Time("time", e.Time),
		slog.String("source", e.Source),
		slog.String("name", e.Name),
		slog.String("region", e.Region),
	)
}

// Caller is who made a call.
type Caller struct {
	// Principal is the caller's ARN. For an assumed role it is the session's:
	// arn:aws:sts::111122223333:assumed-role/deployer/session-1. It is empty
	// when an AWS service acted for itself.
	Principal string
	// Role is the ARN of the IAM role that issued the session, if one did. It
	// has the role's path, which the session's ARN drops.
	Role string
	// FederatedProvider is the ARN of the OIDC provider whose token was traded
	// for the session, if one was.
	FederatedProvider string
	// InvokedBy is the AWS service that made the call, for itself or on the
	// principal's behalf.
	InvokedBy string
}

// Matches reports whether the caller is one of these principals. Each is one
// of:
//
//   - an IAM role's ARN, with its path, which stands for all of its sessions
//   - a principal's full ARN: a user, or one session of a role
//   - an OIDC provider's ARN, which stands for every session it federated
//
// Comparison is exact. A caller that cannot be identified matches nothing.
func (c Caller) Matches(principals []string) bool {
	return slices.ContainsFunc(principals, func(p string) bool {
		return p != "" && (p == c.Principal || p == c.Role || p == c.FederatedProvider)
	})
}

// record is the part of a CloudTrail record that is read.
type record struct {
	EventID            string `json:"eventID"`
	EventTime          string `json:"eventTime"`
	EventSource        string `json:"eventSource"`
	EventName          string `json:"eventName"`
	EventType          string `json:"eventType"`
	AWSRegion          string `json:"awsRegion"`
	RecipientAccountID string `json:"recipientAccountId"`
	ReadOnly           any    `json:"readOnly"`
	ErrorCode          string `json:"errorCode"`
	UserAgent          string `json:"userAgent"`
	SourceIPAddress    string `json:"sourceIPAddress"`

	UserIdentity struct {
		ARN            string `json:"arn"`
		AccountID      string `json:"accountId"`
		Type           string `json:"type"`
		InvokedBy      string `json:"invokedBy"`
		SessionContext struct {
			SessionIssuer struct {
				Type string `json:"type"`
				ARN  string `json:"arn"`
			} `json:"sessionIssuer"`
			WebIDFederationData struct {
				FederatedProvider string `json:"federatedProvider"`
			} `json:"webIdFederationData"`
		} `json:"sessionContext"`
	} `json:"userIdentity"`

	RequestParameters json.RawMessage `json:"requestParameters"`
	ResponseElements  json.RawMessage `json:"responseElements"`
	Resources         []struct {
		ARN string `json:"ARN"`
	} `json:"resources"`
}

// decodeRecord keeps the decoder's error to itself: it can quote the body.
func decodeRecord(body string) (record, error) {
	var r record
	if err := json.Unmarshal([]byte(body), &r); err != nil {
		var typeErr *json.UnmarshalTypeError
		if errors.As(err, &typeErr) {
			return record{}, fmt.Errorf("the record's %s is not a %s", typeErr.Field, typeErr.Type)
		}
		return record{}, errors.New("the record is not JSON")
	}
	return r, nil
}

func (r *record) event() (Event, error) {
	arns := make([]string, 0, len(r.Resources))
	for _, res := range r.Resources {
		arns = append(arns, res.ARN)
	}
	values, err := match.NewValues(r.RequestParameters, r.ResponseElements, arns)
	if err != nil {
		return Event{}, err
	}
	at, err := time.Parse(time.RFC3339, r.EventTime)
	if err != nil {
		return Event{}, errors.New("the record's eventTime is not a time")
	}
	account := r.RecipientAccountID
	if account == "" {
		account = r.UserIdentity.AccountID
	}
	e := Event{
		ID:     r.EventID,
		Time:   at,
		Source: r.EventSource,
		Name:   r.EventName,
		Caller: Caller{
			Principal:         r.UserIdentity.ARN,
			FederatedProvider: r.UserIdentity.SessionContext.WebIDFederationData.FederatedProvider,
			InvokedBy:         r.UserIdentity.InvokedBy,
		},
		Event: match.Event{Account: account, Region: r.AWSRegion, Values: values},
	}
	if issuer := r.UserIdentity.SessionContext.SessionIssuer; issuer.Type == "Role" {
		e.Caller.Role = issuer.ARN
	}
	return e, nil
}

// byService reports whether an AWS service made the call, for itself or on
// somebody's behalf. Most such calls say so in invokedBy. Some carry only the
// service's source address or the user agent of AWS's own code: Lambda retires
// a grant as the function's role, with neither a principal of its own nor
// invokedBy.
func (r *record) byService() bool {
	return r.UserIdentity.InvokedBy != "" ||
		r.UserIdentity.Type == "AWSService" ||
		r.SourceIPAddress == "AWS Internal" ||
		strings.HasSuffix(r.SourceIPAddress, ".amazonaws.com") ||
		strings.HasPrefix(r.UserAgent, "aws-internal/")
}

// Ignore is a call that is dropped because it changes nothing that a
// configuration holds.
type Ignore struct {
	// Source and Name are the call's eventSource and eventName, exactly.
	Source, Name string
	// OnlyByService limits the rule to calls that an AWS service made.
	OnlyByService bool
	// Reason says why, for a reader of the list.
	Reason string
}

// DefaultIgnore is the list that a Tail uses when it is given none. It is
// short on purpose: a call that might change something stays in.
func DefaultIgnore() []Ignore {
	return []Ignore{
		{
			Source: "logs.amazonaws.com", Name: "CreateLogStream",
			Reason: "every cold start of a function creates one, and it would match the log group each time",
		},
		{
			Source: "kms.amazonaws.com", Name: "CreateGrant", OnlyByService: true,
			Reason: "services create short-lived grants to use a key, and they would match the key",
		},
		{
			Source: "kms.amazonaws.com", Name: "RetireGrant", OnlyByService: true,
			Reason: "services retire the grants they created",
		},
		{
			Source: "ssm.amazonaws.com", Name: "RegisterManagedInstance",
			Reason: "the agent on an instance registers itself, and it would match the instance",
		},
		{
			Source: "ec2.amazonaws.com", Name: "SharedSnapshotVolumeCreated",
			Reason: "it tells a shared snapshot's owner of a volume made from it, which changes nothing of the owner's",
		},
	}
}

// Drop says why an event was not delivered.
type Drop string

const (
	// Failed: the call was refused or failed, and so changed nothing.
	Failed Drop = "failed"
	// Ignored: a read, something that is not a call, or a call on the ignore
	// list.
	Ignored Drop = "ignored"
	// Unreadable: the record could not be decoded.
	Unreadable Drop = "unreadable"
)

// drop answers why a record changes nothing and is dropped before delivery,
// or "".
//
// Events of type AwsServiceEvent stay in. A service acting by itself does
// change managed objects: the deletion of a VPC takes its default security
// group and main route table with it, and only such an event names them. An
// event type that is not known here stays in as well.
func (r *record) drop(ignore []Ignore) Drop {
	if r.ErrorCode != "" {
		return Failed
	}
	if r.ReadOnly == true || r.ReadOnly == "true" {
		return Ignored
	}
	switch r.EventType {
	case "AwsConsoleSignIn", "AwsCloudTrailInsight", "AwsVpceEvents":
		return Ignored
	}
	if r.EventSource == "signin.amazonaws.com" {
		return Ignored
	}
	if slices.ContainsFunc(ignore, func(i Ignore) bool {
		return i.Source == r.EventSource && i.Name == r.EventName && (!i.OnlyByService || r.byService())
	}) {
		return Ignored
	}
	return ""
}
