package fakeaws

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/cloudtrail"
	"github.com/aws/smithy-go"
)

// Handler serves the fake to the real SDK, for AWS_ENDPOINT_URL_CLOUDTRAIL and
// AWS_ENDPOINT_URL_STS, and a control surface for a test in another process:
//
//   - PUT /admin/events takes an array of Record; ?delay=30s delays their
//     delivery. It answers their IDs.
//   - PUT /admin/denied takes the array of denied regions.
//   - GET /admin/calls answers Calls.
func (a *AWS) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("PUT /admin/events", func(w http.ResponseWriter, r *http.Request) {
		var records []Record
		if !read(w, r, &records) {
			return
		}
		var delay time.Duration
		if s := r.URL.Query().Get("delay"); s != "" {
			d, err := time.ParseDuration(s)
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			delay = d
		}
		ids := []string{}
		for _, rec := range records {
			id, err := a.Add(rec, delay)
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			ids = append(ids, id)
		}
		write(w, http.StatusOK, "application/json", ids)
	})
	mux.HandleFunc("PUT /admin/denied", func(w http.ResponseWriter, r *http.Request) {
		var regions []string
		if read(w, r, &regions) {
			a.Deny(regions...)
			write(w, http.StatusOK, "application/json", regions)
		}
	})
	mux.HandleFunc("GET /admin/calls", func(w http.ResponseWriter, _ *http.Request) {
		write(w, http.StatusOK, "application/json", a.Calls())
	})
	mux.HandleFunc("POST /", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.Header.Get("X-Amz-Target"), ".LookupEvents") {
			a.serveLookup(w, r)
			return
		}
		a.serveSTS(w, r)
	})
	return mux
}

func read(w http.ResponseWriter, r *http.Request, into any) bool {
	if err := json.NewDecoder(r.Body).Decode(into); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return false
	}
	return true
}

func write(w http.ResponseWriter, code int, contentType string, v any) {
	w.Header().Set("Content-Type", contentType)
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

const awsJSON = "application/x-amz-json-1.1"

func (a *AWS) serveLookup(w http.ResponseWriter, r *http.Request) {
	key, region := scopeOf(r.Header.Get("Authorization"))
	a.signedBy(key)
	var req struct {
		StartTime, EndTime *float64
		NextToken          *string
	}
	if !read(w, r, &req) {
		return
	}
	out, err := a.Trail(region).LookupEvents(r.Context(), &cloudtrail.LookupEventsInput{
		StartTime: seconds(req.StartTime), EndTime: seconds(req.EndTime), NextToken: req.NextToken,
	})
	var api smithy.APIError
	if errors.As(err, &api) {
		write(w, http.StatusBadRequest, awsJSON, map[string]string{"__type": api.ErrorCode(), "message": api.ErrorMessage()})
		return
	}
	type jsonEvent struct {
		EventID         *string `json:"EventId"`
		EventTime       int64
		CloudTrailEvent *string
	}
	res := struct {
		Events    []jsonEvent
		NextToken *string `json:",omitempty"`
	}{Events: []jsonEvent{}, NextToken: out.NextToken}
	for _, e := range out.Events {
		res.Events = append(res.Events, jsonEvent{e.EventId, e.EventTime.Unix(), e.CloudTrailEvent})
	}
	write(w, http.StatusOK, awsJSON, res)
}

func seconds(f *float64) *time.Time {
	if f == nil {
		return nil
	}
	t := time.Unix(int64(*f), 0)
	return &t
}

func (a *AWS) serveSTS(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "text/xml")
	switch action := r.PostForm.Get("Action"); action {
	case "GetCallerIdentity":
		key, _ := scopeOf(r.Header.Get("Authorization"))
		a.signedBy(key)
		_, _ = fmt.Fprintf(w, `<GetCallerIdentityResponse xmlns="https://sts.amazonaws.com/doc/2011-06-15/"><GetCallerIdentityResult>`+
			`<Arn>%s</Arn><UserId>AROAEXAMPLE:e2e</UserId><Account>%s</Account></GetCallerIdentityResult></GetCallerIdentityResponse>`, callerARN, Account)
	case "AssumeRoleWithWebIdentity":
		claims := json.RawMessage("null")
		if p := strings.Split(r.PostForm.Get("WebIdentityToken"), "."); len(p) == 3 {
			if b, err := base64.RawURLEncoding.DecodeString(p[1]); err == nil && json.Valid(b) {
				claims = b
			}
		}
		a.mu.Lock()
		a.calls.WebIdentities = append(a.calls.WebIdentities, WebIdentity{Role: r.PostForm.Get("RoleArn"), Claims: claims})
		a.mu.Unlock()
		_, _ = fmt.Fprintf(w, `<AssumeRoleWithWebIdentityResponse xmlns="https://sts.amazonaws.com/doc/2011-06-15/"><AssumeRoleWithWebIdentityResult>`+
			`<Credentials><AccessKeyId>FAKEFROMWEBIDENTITY</AccessKeyId><SecretAccessKey>fake</SecretAccessKey><SessionToken>fake</SessionToken>`+
			`<Expiration>%s</Expiration></Credentials><AssumedRoleUser><Arn>%s</Arn><AssumedRoleId>AROAEXAMPLE:e2e</AssumedRoleId></AssumedRoleUser>`+
			`</AssumeRoleWithWebIdentityResult></AssumeRoleWithWebIdentityResponse>`, time.Now().Add(time.Hour).UTC().Format(time.RFC3339), callerARN)
	default:
		http.Error(w, "fakeaws does not know the action "+action, http.StatusBadRequest)
	}
}
