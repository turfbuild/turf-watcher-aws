// Package fakeaws is the part of AWS that the watcher calls, in memory, for
// tests: CloudTrail's LookupEvents in every region, and STS's GetCallerIdentity
// and AssumeRoleWithWebIdentity. A test uses it as a client, or over HTTP with
// the real SDK (Handler).
package fakeaws

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cloudtrail"
	"github.com/aws/aws-sdk-go-v2/service/cloudtrail/types"
	"github.com/aws/aws-sdk-go-v2/service/sts"
	"github.com/aws/smithy-go"
)

// Account is the fake's own account.
const Account = "111122223333"

const pageSize = 50

// AWS is one fake account.
type AWS struct {
	mu     sync.Mutex
	events []event
	denied map[string]bool
	calls  Calls
}

type event struct {
	region, id  string
	at, visible time.Time
	body        string
}

// Calls is what the fake was asked.
type Calls struct {
	// Lookups counts LookupEvents by region, the denied ones included.
	Lookups map[string]int `json:"lookups"`
	// AccessKeys are the keys that signed requests over HTTP, each once.
	AccessKeys []string `json:"access_keys"`
	// WebIdentities are the roles assumed with a web identity token.
	WebIdentities []WebIdentity `json:"web_identities"`
}

// WebIdentity is one AssumeRoleWithWebIdentity.
type WebIdentity struct {
	Role string `json:"role"`
	// Claims are the token's, unverified. The token itself is not kept.
	Claims json.RawMessage `json:"claims"`
}

// New makes an account in which nothing has happened.
func New() *AWS {
	return &AWS{denied: map[string]bool{}, calls: Calls{Lookups: map[string]int{}}}
}

// Record is a CloudTrail record, or the part of one that a test cares about.
type Record map[string]any

// Add records a call. It shows in Event history after a delay. What the record
// does not say is filled in: an ID, the time (now), the account, that it is a
// write, and us-west-2.
func (a *AWS) Add(r Record, delay time.Duration) (id string, err error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	full := Record{
		"eventID":   fmt.Sprintf("00000000-0000-4000-8000-%012d", len(a.events)+1),
		"eventTime": time.Now().UTC().Format(time.RFC3339), "awsRegion": "us-west-2", "recipientAccountId": Account,
		"eventType": "AwsApiCall", "eventCategory": "Management", "readOnly": false,
	}
	for k, v := range r {
		full[k] = v
	}
	e := event{}
	var ok [3]bool
	var at string
	e.id, ok[0] = full["eventID"].(string)
	e.region, ok[1] = full["awsRegion"].(string)
	at, ok[2] = full["eventTime"].(string)
	if ok != [3]bool{true, true, true} {
		return "", fmt.Errorf("eventID, awsRegion and eventTime are strings")
	}
	if e.at, err = time.Parse(time.RFC3339, at); err != nil {
		return "", err
	}
	e.visible = time.Now().Add(delay)
	body, err := json.Marshal(full)
	if err != nil {
		return "", err
	}
	e.body = string(body)
	a.events = append(a.events, e)
	slices.SortFunc(a.events, newerFirst)
	return e.id, nil
}

func newerFirst(x, y event) int { return cmp.Or(y.at.Compare(x.at), cmp.Compare(y.id, x.id)) }

// Deny makes these the regions in which LookupEvents is denied.
func (a *AWS) Deny(regions ...string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.denied = map[string]bool{}
	for _, r := range regions {
		a.denied[r] = true
	}
}

// Calls answers what was asked so far.
func (a *AWS) Calls() Calls {
	a.mu.Lock()
	defer a.mu.Unlock()
	b, _ := json.Marshal(a.calls)
	var out Calls
	_ = json.Unmarshal(b, &out)
	return out
}

// Trail is CloudTrail in one region.
func (a *AWS) Trail(region string) *Trail { return &Trail{a, region} }

// Trail implements trail.LookupAPI.
type Trail struct {
	a      *AWS
	region string
}

// LookupEvents answers a page, newest first.
func (t *Trail) LookupEvents(_ context.Context, in *cloudtrail.LookupEventsInput, _ ...func(*cloudtrail.Options)) (*cloudtrail.LookupEventsOutput, error) {
	a := t.a
	a.mu.Lock()
	defer a.mu.Unlock()
	a.calls.Lookups[t.region]++
	if a.denied[t.region] {
		return nil, &smithy.GenericAPIError{Code: "AccessDeniedException", Message: "not authorized to perform: cloudtrail:LookupEvents"}
	}
	skip := 0
	if in.NextToken != nil {
		// How many events, from the oldest on, were not answered yet: so a newer
		// event does not move the place.
		left, err := strconv.Atoi(*in.NextToken)
		if err != nil || left > len(a.events) {
			return nil, &smithy.GenericAPIError{Code: "InvalidNextTokenException"}
		}
		skip = len(a.events) - left
	}
	out := &cloudtrail.LookupEventsOutput{}
	for i, e := range a.events[skip:] {
		if len(out.Events) == pageSize {
			out.NextToken = aws.String(strconv.Itoa(len(a.events) - skip - i))
			break
		}
		if e.region != t.region || e.visible.After(time.Now()) ||
			in.StartTime != nil && e.at.Before(*in.StartTime) || in.EndTime != nil && e.at.After(*in.EndTime) {
			continue
		}
		out.Events = append(out.Events, types.Event{EventId: aws.String(e.id), EventTime: aws.Time(e.at), CloudTrailEvent: aws.String(e.body)})
	}
	return out, nil
}

// GetCallerIdentity answers the account.
func (a *AWS) GetCallerIdentity(context.Context, *sts.GetCallerIdentityInput, ...func(*sts.Options)) (*sts.GetCallerIdentityOutput, error) {
	return &sts.GetCallerIdentityOutput{Account: aws.String(Account), Arn: aws.String(callerARN)}, nil
}

const callerARN = "arn:aws:sts::" + Account + ":assumed-role/turf-watcher/e2e"

func (a *AWS) signedBy(accessKey string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if accessKey != "" && !slices.Contains(a.calls.AccessKeys, accessKey) {
		a.calls.AccessKeys = append(a.calls.AccessKeys, accessKey)
	}
}

// scopeOf is the key and the region in a signature's scope:
// Credential=<key>/<date>/<region>/<service>/aws4_request.
func scopeOf(authorization string) (accessKey, region string) {
	_, rest, _ := strings.Cut(authorization, "Credential=")
	scope, _, _ := strings.Cut(rest, ",")
	if p := strings.Split(scope, "/"); len(p) >= 4 {
		return p[0], p[2]
	}
	return "", ""
}
