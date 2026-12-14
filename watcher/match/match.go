// Package match finds the watched objects that a call wrote. It is an index
// from a resource type and the attributes of an identity to the items of a watch
// set. Comparison is exact. What a call wrote is package service's to say.
package match

import (
	"encoding/json"
	"errors"
	"maps"
	"slices"
	"strings"

	"github.com/turfbuild/turf-watcher-aws/watcher/service"
)

// Item is one item of a watch set.
type Item struct {
	// Identity is its identity, a JSON object.
	Identity string
	// Types are the resource types that hold the identity.
	Types []string
}

// Scope says which account's calls an index is for. Both are optional.
type Scope struct {
	// Account makes the items of any other account uncovered.
	Account string
	// Partition is where global services are looked for. When it is empty, the
	// first identity that names a region or an ARN decides, and "aws" when none
	// does.
	Partition string
}

// Index holds one watch set. It is read-only once built, so any number of
// goroutines may use it.
type Index struct {
	items    []item
	regions  []string
	anyTypes bool
	// exact finds items by type, region and the whole identity.
	exact map[string][]int
	// having finds them by type, region and one attribute, for the types that a
	// call can take along with something else.
	having map[attribute][]int
}

type item struct {
	account, region string
	uncovered       string
	// attributes are the identity's by type, as the rules read them.
	attributes map[string]map[string]string
}

type attribute struct{ typ, region, name, value string }

// Why an item is uncovered, beside service.Registry.Covered.
const (
	ReasonOtherAccount = "another account"
	ReasonNotObject    = "the identity is not a JSON object"
	ReasonNoRegion     = "the identity names no region"
	ReasonNoTypes      = "the engine names no resource type for it"
)

// NewIndex indexes a watch set. The index answers with positions in it.
func NewIndex(rules *service.Registry, items []Item, scope Scope) *Index {
	ix := &Index{items: make([]item, len(items)), exact: make(map[string][]int, len(items)), having: map[attribute][]int{}}

	partition := scope.Partition
	parsed := make([]identity, len(items))
	for i, it := range items {
		ix.anyTypes = ix.anyTypes || len(it.Types) > 0
		id, err := parse(it.Identity)
		if err != nil {
			ix.items[i].uncovered = ReasonNotObject
			continue
		}
		parsed[i] = id
		if partition == "" {
			partition = id.partition
		}
	}

	regions := map[string]struct{}{}
	for i, it := range items {
		x, id := &ix.items[i], parsed[i]
		if x.uncovered != "" {
			continue
		}
		x.account, x.region = id.account, id.region
		if scope.Account != "" && x.account != "" && x.account != scope.Account {
			x.uncovered = ReasonOtherAccount
			continue
		}
		if len(it.Types) == 0 {
			x.uncovered = ReasonNoTypes
			continue
		}
		x.attributes = make(map[string]map[string]string, len(it.Types))
		for _, typ := range it.Types {
			if why := rules.Covered(typ); why != "" {
				// The object is watched for its other types all the same.
				x.uncovered = why
				continue
			}
			if x.region == "" && rules.Global(typ) {
				x.region = globalRegion(partition)
			}
			if x.region == "" {
				x.uncovered = ReasonNoRegion
				continue
			}
			attrs := rules.Identity(typ, id.attributes)
			x.attributes[typ] = attrs
			regions[x.region] = struct{}{}
			k := key(typ, x.region, attrs)
			ix.exact[k] = append(ix.exact[k], i)
			if !rules.Partial(typ) {
				continue
			}
			for name, value := range attrs {
				a := attribute{typ, x.region, name, value}
				ix.having[a] = append(ix.having[a], i)
			}
		}
	}
	ix.regions = slices.Sorted(maps.Keys(regions))
	return ix
}

func key(typ, region string, attrs map[string]string) string {
	var b strings.Builder
	b.WriteString(typ + "\x00" + region)
	for _, name := range slices.Sorted(maps.Keys(attrs)) {
		b.WriteString("\x00" + name + "\x00" + attrs[name])
	}
	return b.String()
}

// Match answers the items that these objects are, in ascending order, for
// objects that a call in this account and region wrote.
func (ix *Index) Match(account, region string, objects []service.Object) []int {
	var found []int
	for _, o := range objects {
		candidates := ix.exact[key(o.Type, region, o.Attributes)]
		if o.Partial {
			candidates = ix.partial(region, o)
		}
		for _, i := range candidates {
			if a := ix.items[i].account; a == "" || a == account {
				found = append(found, i)
			}
		}
	}
	slices.Sort(found)
	return slices.Compact(found)
}

// partial answers the items that have all of an object's attributes.
func (ix *Index) partial(region string, o service.Object) []int {
	var fewest []int
	first := true
	for name, value := range o.Attributes {
		if with := ix.having[attribute{o.Type, region, name, value}]; first || len(with) < len(fewest) {
			fewest, first = with, false
		}
	}
	var out []int
	for _, i := range fewest {
		attrs := ix.items[i].attributes[o.Type]
		all := true
		for name, value := range o.Attributes {
			all = all && attrs[name] == value
		}
		if all {
			out = append(out, i)
		}
	}
	return out
}

// Regions are the regions in which a call can write an item, sorted.
func (ix *Index) Regions() []string { return slices.Clone(ix.regions) }

// Region is an item's region, or "" when no call can write it.
func (ix *Index) Region(i int) string { return ix.items[i].region }

// Uncovered says why some write of an item would be missed, or "".
func (ix *Index) Uncovered(i int) string { return ix.items[i].uncovered }

// Typed reports whether any item names its resource types. An engine that names
// none is older than the types.
func (ix *Index) Typed() bool { return ix.anyTypes }

// identity is what an identity says about where its object is, and the rest.
type identity struct {
	// account, region and partition are empty when it does not say.
	account, region, partition string
	attributes                 map[string]any
}

func parse(identityJSON string) (identity, error) {
	dec := json.NewDecoder(strings.NewReader(identityJSON))
	dec.UseNumber()
	var id identity
	if err := dec.Decode(&id.attributes); err != nil || id.attributes == nil {
		return identity{}, errors.New(ReasonNotObject)
	}
	id.account, _ = id.attributes["account_id"].(string)
	id.region, _ = id.attributes["region"].(string)
	delete(id.attributes, "account_id")
	delete(id.attributes, "region")
	// An identity without them has them in its ARN, when it is one.
	for _, name := range slices.Sorted(maps.Keys(id.attributes)) {
		s, _ := id.attributes[name].(string)
		p := strings.SplitN(s, ":", 6)
		if len(p) < 6 || p[0] != "arn" {
			continue
		}
		if id.partition == "" {
			id.partition = p[1]
		}
		if id.region == "" {
			id.region = p[3]
		}
		// The account of a policy that AWS owns is "aws".
		if id.account == "" && p[4] != "aws" {
			id.account = p[4]
		}
	}
	if id.partition == "" && id.region != "" {
		id.partition = partitionOf(id.region)
	}
	return id, nil
}

func partitionOf(region string) string {
	switch {
	case strings.HasPrefix(region, "us-gov-"):
		return "aws-us-gov"
	case strings.HasPrefix(region, "cn-"):
		return "aws-cn"
	}
	return "aws"
}

// globalRegion is where a partition records the calls to its global services,
// such as IAM.
func globalRegion(partition string) string {
	switch partition {
	case "aws-us-gov":
		return "us-gov-west-1"
	case "aws-cn":
		return "cn-north-1"
	}
	return "us-east-1"
}
