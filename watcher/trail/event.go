package trail

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"time"
)

// Event is one successful write that CloudTrail recorded.
type Event struct {
	ID string
	// Time is when the call was made. CloudTrail records whole seconds.
	Time time.Time
	// Source and Name are the call, such as lambda.amazonaws.com and
	// UpdateFunctionConfiguration20150331v2.
	Source, Name string
	Caller       Caller
	// Account and Region are where the call was recorded.
	Account, Region string
	// Request and Response are the call's bodies. Drop the event once they were
	// read, and log nothing from them.
	Request, Response Body
	// Resources are the ARNs that the event itself lists, each in an object. An
	// event of something that a service did by itself has them and no request.
	Resources Body
	// Additional is the event's additionalEventData, where some services put
	// what they did by themselves: RAM, the resource of an association.
	Additional Body
}

// Body is the request or the response of a call, decoded. It is content, so it
// does not print itself.
type Body struct{ value any }

// Value is the decoded JSON, with numbers as json.Number. It is nil when the
// record has none.
func (b Body) Value() any { return b.value }

// String names no content.
func (b Body) String() string { return "(not shown)" }

// GoString names no content.
func (b Body) GoString() string { return b.String() }

func decodeBody(raw json.RawMessage) (Body, error) {
	if len(raw) == 0 {
		return Body{}, nil
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var b Body
	if err := dec.Decode(&b.value); err != nil {
		// The decoder's error can quote the body, so it is not passed on.
		return Body{}, fmt.Errorf("a body of %d bytes is not JSON", len(raw))
	}
	return b, nil
}

// LogValue leaves the bodies out.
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

	UserIdentity struct {
		ARN            string `json:"arn"`
		AccountID      string `json:"accountId"`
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
	Resources         json.RawMessage `json:"resources"`
	Additional        json.RawMessage `json:"additionalEventData"`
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
	request, err := decodeBody(r.RequestParameters)
	if err != nil {
		return Event{}, err
	}
	response, err := decodeBody(r.ResponseElements)
	if err != nil {
		return Event{}, err
	}
	resources, err := decodeBody(r.Resources)
	if err != nil {
		return Event{}, err
	}
	additional, err := decodeBody(r.Additional)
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
		Account:    account,
		Region:     r.AWSRegion,
		Request:    request,
		Response:   response,
		Resources:  resources,
		Additional: additional,
	}
	if issuer := r.UserIdentity.SessionContext.SessionIssuer; issuer.Type == "Role" {
		e.Caller.Role = issuer.ARN
	}
	return e, nil
}

// Drop says why an event was not delivered.
type Drop string

const (
	// Failed: the call was refused or failed, and so changed nothing.
	Failed Drop = "failed"
	// Ignored: a read, or something that is not a call.
	Ignored Drop = "ignored"
	// Unreadable: the record could not be decoded.
	Unreadable Drop = "unreadable"
)

// drop answers why a record is dropped before delivery, or "": it is no
// successful write. Whether a write matters is for the rules to say.
//
// Events of type AwsServiceEvent stay in. A service acting by itself does
// change objects: the deletion of a VPC takes its default security group and
// main route table with it, and only such an event names them. An event type
// that is not known here stays in as well.
func (r *record) drop() Drop {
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
	return ""
}

// Decode reads one CloudTrail record, whether or not a Tail would deliver it.
func Decode(record string) (Event, error) {
	r, err := decodeRecord(record)
	if err != nil {
		return Event{}, err
	}
	return r.event()
}
