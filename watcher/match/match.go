// Package match answers which watched objects an AWS API call may concern.
//
// An object is known only by its resource identity, a JSON object such as
//
//	{"account_id":"111122223333","region":"us-west-2","function_name":"hello"}
//
// with no resource type. An event concerns it when the account and region are
// the same and every other value of the identity appears somewhere among the
// event's values. There is no table of services or calls. An event therefore
// also matches objects it only mentions: creating a subnet matches its VPC.
// That costs a read that finds nothing. Missing a change would be worse.
package match

import (
	"maps"
	"slices"
)

// Event is the part of a CloudTrail event that matching needs.
type Event struct {
	// Account is the account that recorded the event (recipientAccountId).
	Account string
	// Region is where it was recorded (awsRegion).
	Region string
	Values Values
}

// Index holds one watch set. It is read-only once built, so any number of
// goroutines may use it.
type Index struct {
	items   []item
	regions []string
	// byValue finds the items of a region by one of their values, the one that
	// the fewest of the region's items have. Every item is in it once.
	byValue map[key][]int
}

type item struct {
	account, region string
	// values must all be in the event. The first is the item's key.
	values []string
	// unmatchable says why no event can match, or is empty.
	unmatchable string
}

type key struct{ region, value string }

// Reasons an item is unmatchable.
const (
	// ReasonNoValues: the identity is only an account and a region.
	ReasonNoValues = "the identity names only an account and a region, so no event can be told to concern it"
	// ReasonOtherAccount: the object is in an account other than the scope's.
	ReasonOtherAccount = "another account"
	// ReasonNotObject: the identity could not be read.
	ReasonNotObject = "the identity is not a JSON object"
)

// Scope says which account's events an index is for. Both are optional.
type Scope struct {
	// Account makes the items of any other account unmatchable.
	Account string
	// Partition decides the region of identities that name none, such as an
	// IAM role's. When it is empty, the first identity that does name a region
	// or an ARN decides for the rest, and "aws" when none does.
	Partition string
}

// NewIndex indexes a watch set's identities. The index answers with positions
// in this slice.
func NewIndex(identities []string, scope Scope) *Index {
	partition := scope.Partition
	ix := &Index{items: make([]item, len(identities)), byValue: make(map[key][]int, len(identities))}

	parsed := make([]identity, len(identities))
	for i, s := range identities {
		id, err := parseIdentity(s)
		if err != nil {
			ix.items[i].unmatchable = ReasonNotObject
			continue
		}
		parsed[i] = id
		if partition == "" {
			partition = id.partition
		}
	}

	regions := map[string]struct{}{}
	count := make(map[key]int, len(identities))
	for i, id := range parsed {
		it := &ix.items[i]
		if it.unmatchable != "" {
			continue
		}
		it.account, it.region = id.account, id.regionIn(partition)
		if scope.Account != "" && it.account != "" && it.account != scope.Account {
			it.unmatchable = ReasonOtherAccount
			continue
		}
		if len(id.values) == 0 {
			it.unmatchable = ReasonNoValues
			continue
		}
		it.values = id.values
		regions[it.region] = struct{}{}
		for j, v := range it.values {
			if d, ok := domainName(v); ok {
				it.values[j] = d
			}
			count[key{it.region, it.values[j]}]++
		}
	}

	for i := range ix.items {
		it := &ix.items[i]
		if it.unmatchable != "" {
			continue
		}
		rarest := 0
		for j, v := range it.values {
			if count[key{it.region, v}] < count[key{it.region, it.values[rarest]}] {
				rarest = j
			}
		}
		it.values[0], it.values[rarest] = it.values[rarest], it.values[0]
		k := key{it.region, it.values[0]}
		ix.byValue[k] = append(ix.byValue[k], i)
	}
	ix.regions = slices.Sorted(maps.Keys(regions))
	return ix
}

// Match answers the positions of the items that an event may concern, in
// ascending order. Objects that share an identity all match.
func (ix *Index) Match(e Event) []int {
	var found []int
	for v := range e.Values.set {
		for _, i := range ix.byValue[key{e.Region, v}] {
			if ix.items[i].concerns(e) {
				found = append(found, i)
			}
		}
	}
	slices.Sort(found)
	return found
}

// concerns checks what the index did not: the account and the other values.
func (it *item) concerns(e Event) bool {
	if it.account != "" && it.account != e.Account {
		return false
	}
	for _, v := range it.values[1:] {
		if !e.Values.has(v) {
			return false
		}
	}
	return true
}

// Regions are the regions whose events can match an item, sorted. An
// unmatchable item adds none.
func (ix *Index) Regions() []string { return slices.Clone(ix.regions) }

// Region is the region of one item, as function Region answers it. It is empty
// for an identity that could not be read.
func (ix *Index) Region(i int) string { return ix.items[i].region }

// Unmatchable answers why no event can ever match an item, or "" when one can.
// Such an item is not covered.
func (ix *Index) Unmatchable(i int) string { return ix.items[i].unmatchable }
