package match

import (
	"bytes"
	"encoding/json"
	"errors"
	"maps"
	"net/url"
	"slices"
	"strings"
)

// The partitions with a known global region.
const (
	PartitionAWS      = "aws"
	PartitionGovCloud = "aws-us-gov"
	PartitionChina    = "aws-cn"
)

// GlobalRegion is the region in which a partition records the calls to its
// global services, such as IAM. An unknown partition answers us-east-1.
func GlobalRegion(partition string) string {
	switch partition {
	case PartitionGovCloud:
		return "us-gov-west-1"
	case PartitionChina:
		return "cn-north-1"
	default:
		return "us-east-1"
	}
}

// Region is the region whose events can concern an identity: its region, else
// the one in its ARN, else the one in its URL's host (an SQS queue), else the
// partition's global region. The identity's own ARN decides the partition when
// it has one; partition is for the identities that have none.
func Region(identityJSON, partition string) (string, error) {
	id, err := parseIdentity(identityJSON)
	if err != nil {
		return "", err
	}
	return id.regionIn(partition), nil
}

// identity is what one watch set item says about where it is and which values
// an event must name.
type identity struct {
	// account, region and partition are empty when the identity does not say.
	account, region, partition string
	// values are the other attributes' values.
	values []string
}

func (id identity) regionIn(partition string) string {
	if id.region != "" {
		return id.region
	}
	if id.partition != "" {
		partition = id.partition
	}
	return GlobalRegion(partition)
}

func parseIdentity(identityJSON string) (identity, error) {
	dec := json.NewDecoder(bytes.NewReader([]byte(identityJSON)))
	dec.UseNumber()
	var attrs map[string]any
	if err := dec.Decode(&attrs); err != nil || attrs == nil {
		return identity{}, errors.New("the identity is not a JSON object")
	}

	var id identity
	var accounts []string
	var region string // from an ARN or a URL
	// Sorted, so that the first ARN to name a region is always the same one.
	for _, name := range slices.Sorted(maps.Keys(attrs)) {
		eachScalar(attrs[name], func(s string) {
			switch name {
			case "account_id":
				id.account = s
				return
			case "region":
				id.region = s
				return
			}
			id.values = append(id.values, s)
			l := locate(s)
			if l.account != "" && !slices.Contains(accounts, l.account) {
				accounts = append(accounts, l.account)
			}
			if region == "" {
				region = l.region
			}
			if id.partition == "" {
				id.partition = l.partition
			}
		})
	}
	if id.region == "" {
		id.region = region
	}
	// Two accounts in one identity do not say which of them it is in.
	if id.account == "" && len(accounts) == 1 {
		id.account = accounts[0]
	}
	if id.partition == "" {
		id.partition = regionPartition(id.region)
	}
	slices.Sort(id.values)
	id.values = slices.Compact(id.values)
	return id, nil
}

type location struct{ partition, region, account string }

// locate reads what an ARN or a queue's URL says about where it is.
func locate(s string) location {
	if a, ok := parseARN(s); ok {
		l := location{partition: a.partition, region: a.region}
		// The account of a policy that AWS owns is "aws".
		if isAccountID(a.account) {
			l.account = a.account
		}
		return l
	}
	if !strings.HasPrefix(s, "https://") {
		return location{}
	}
	u, err := url.Parse(s)
	if err != nil || !strings.HasSuffix(strings.TrimSuffix(u.Hostname(), ".cn"), ".amazonaws.com") {
		return location{}
	}
	var l location
	for label := range strings.SplitSeq(u.Hostname(), ".") {
		if isRegion(label) {
			l.region = label
			l.partition = regionPartition(label)
			break
		}
	}
	if first, _, _ := strings.Cut(strings.TrimPrefix(u.Path, "/"), "/"); isAccountID(first) {
		l.account = first
	}
	return l
}

type arn struct{ partition, region, account, resource string }

// parseARN splits arn:partition:service:region:account:resource. The region
// and account are empty for a bucket, and the region for a global service.
func parseARN(s string) (arn, bool) {
	if !strings.HasPrefix(s, "arn:") {
		return arn{}, false
	}
	p := strings.SplitN(s, ":", 6)
	if len(p) < 6 || p[5] == "" {
		return arn{}, false
	}
	return arn{partition: p[1], region: p[3], account: p[4], resource: p[5]}, true
}

// isRegion reports whether s is shaped like us-west-2 or us-gov-west-1.
func isRegion(s string) bool {
	p := strings.Split(s, "-")
	if len(p) < 3 || len(p[0]) != 2 {
		return false
	}
	for _, word := range p[:len(p)-1] {
		if word == "" || strings.Trim(word, "abcdefghijklmnopqrstuvwxyz") != "" {
			return false
		}
	}
	n := p[len(p)-1]
	return n != "" && strings.Trim(n, "0123456789") == ""
}

// regionPartition is empty for an empty region.
func regionPartition(region string) string {
	switch {
	case region == "":
		return ""
	case strings.HasPrefix(region, "us-gov-"):
		return PartitionGovCloud
	case strings.HasPrefix(region, "cn-"):
		return PartitionChina
	default:
		return PartitionAWS
	}
}
