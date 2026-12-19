package main

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/turfbuild/turf-watcher-aws/watcher/service"
)

// compare prints how far each draft agrees with the hand-written rules of the
// same service: types, calls by type, the fields they read, and the calls that
// are listed with a reason.
func compare(drafts []*draft, identities map[string][]string) {
	hand := map[string]service.Service{}
	for _, s := range service.All() {
		hand[s.Source] = s
	}
	fmt.Println("| Service | Types hand / draft / both | Calls by type hand / draft / both | Fields agree | Formats: hand / flagged / flagged needlessly | No-identity lists agree | TODOs |")
	fmt.Println("|---|---|---|---|---|---|---|")
	var details []string
	for _, d := range drafts {
		h, ok := hand[d.Service.Source]
		if !ok {
			continue
		}
		ht, dt := types(h), types(d.Service)
		hp, dp := pairs(h, false), pairs(d.Service, false)
		agree, compared, formats, flagged, falseFlags := 0, 0, 0, 0, 0
		for p := range hp {
			if !dp[p] {
				continue
			}
			compared++
			handRules, draftRules := rulesFor(h, p), rulesFor(d.Service, p)
			if fieldsAgree(handRules, draftRules) {
				agree++
			}
			if usesFormat(handRules) {
				formats++
				if flagsFormat(draftRules) {
					flagged++
				}
			} else if flagsFormat(draftRules) {
				falseFlags++
			}
		}
		// Calls the hand rules list as written by a type with no identity.
		listsHand, listsBoth := 0, 0
		for why, calls := range h.NotMapped {
			if !strings.HasSuffix(why, " has no identity") {
				continue
			}
			for _, c := range calls {
				listsHand++
				if slices.Contains(d.Service.NotMapped[why], c) {
					listsBoth++
				}
			}
		}
		todos := 0
		for _, r := range d.Service.Rules {
			if hasTODO(r) {
				todos++
			}
		}
		for why, calls := range d.Service.NotMapped {
			if strings.HasPrefix(why, todo) {
				todos += len(calls)
			}
		}
		todos += len(d.Service.Without)
		fmt.Printf("| %s | %d / %d / %d | %d / %d / %d | %d of %d | %d / %d / %d | %d of %d | %d |\n", d.Name,
			len(ht), len(dt), len(intersect(ht, dt)), len(hp), len(dp), len(intersect(hp, dp)),
			agree, compared, formats, flagged, falseFlags, listsBoth, listsHand, todos)

		details = append(details, "## "+d.Name)
		details = append(details, "types missed: "+strings.Join(minus(ht, dt), " "))
		details = append(details, "types extra: "+strings.Join(minus(dt, ht), " "))
		details = append(details, "calls missed: "+strings.Join(minus(hp, dp), " "))
		details = append(details, "calls extra: "+strings.Join(minus(dp, hp), " "))
		goesWith := pairs(h, true)
		details = append(details, fmt.Sprintf("hand GoesWith pairs (not drafted): %d", len(goesWith)))
		var disagree []string
		for p := range hp {
			if dp[p] && !fieldsAgree(rulesFor(h, p), rulesFor(d.Service, p)) {
				disagree = append(disagree, p+" hand "+describe(rulesFor(h, p))+" draft "+describe(rulesFor(d.Service, p)))
			}
		}
		slices.Sort(disagree)
		details = append(details, "fields disagree:")
		details = append(details, disagree...)
	}
	fmt.Println()
	fmt.Println(strings.Join(details, "\n"))
}

func types(s service.Service) map[string]bool {
	out := map[string]bool{}
	for _, r := range s.Rules {
		out[r.Type] = true
	}
	return out
}

// pairs are type:call, from Calls, or from GoesWith.
func pairs(s service.Service, goesWith bool) map[string]bool {
	out := map[string]bool{}
	for _, r := range s.Rules {
		calls := r.Calls
		if goesWith {
			calls = r.GoesWith
		}
		for _, c := range calls {
			out[r.Type+":"+c] = true
		}
	}
	return out
}

func rulesFor(s service.Service, pair string) []service.Rule {
	typ, call, _ := strings.Cut(pair, ":")
	var out []service.Rule
	for _, r := range s.Rules {
		if r.Type == typ && slices.Contains(r.Calls, call) {
			out = append(out, r)
		}
	}
	return out
}

// fieldsAgree: some draft rule reads each attribute of some hand rule at one of
// the same paths, whatever the format.
func fieldsAgree(hand, draft []service.Rule) bool {
	for _, h := range hand {
		for _, d := range draft {
			ok := len(h.Identity) == len(d.Identity)
			for name, from := range h.Identity {
				ok = ok && slices.ContainsFunc(d.Identity[name], func(df service.From) bool {
					return slices.ContainsFunc(from, func(hf service.From) bool { return strings.EqualFold(hf.Path, df.Path) })
				})
			}
			if ok {
				return true
			}
		}
	}
	return false
}

func usesFormat(rules []service.Rule) bool {
	for _, r := range rules {
		for _, from := range r.Identity {
			for _, f := range from {
				if f.Format != "" {
					return true
				}
			}
		}
	}
	return false
}

func flagsFormat(rules []service.Rule) bool {
	for _, r := range rules {
		for _, from := range r.Identity {
			for _, f := range from {
				if f.Format == todo {
					return true
				}
			}
		}
	}
	return false
}

func describe(rules []service.Rule) string {
	var out []string
	for _, r := range rules {
		var parts []string
		for _, name := range slices.Sorted(maps.Keys(r.Identity)) {
			var from []string
			for _, f := range r.Identity[name] {
				s := f.Path
				if f.Format != "" {
					s += "|" + string(f.Format)
				}
				from = append(from, s)
			}
			parts = append(parts, name+"="+strings.Join(from, ","))
		}
		out = append(out, "{"+strings.Join(parts, " ")+"}")
	}
	return strings.Join(out, "")
}

func intersect(a, b map[string]bool) []string {
	var out []string
	for k := range a {
		if b[k] {
			out = append(out, k)
		}
	}
	return out
}

func minus(a, b map[string]bool) []string {
	var out []string
	for k := range a {
		if !b[k] {
			out = append(out, k)
		}
	}
	slices.Sort(out)
	return out
}
