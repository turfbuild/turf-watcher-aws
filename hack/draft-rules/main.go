// Command draft-rules drafts the rules of AWS services for the watcher, from
// the AWS provider's source, AWS's API models and the copies of AWS's service
// reference. What it writes is reviewed and then owned by hand: it marks what
// it cannot decide with TODO, which the watcher's tests reject.
//
//	go run . -provider ~/src/terraform-provider-aws -models ~/src/api-models-aws \
//	    -packages eks,ecs -out ../../watcher/service
//
// -only-new drafts only the types that no rule or reason covers yet, for a
// newer provider. -calibrate compares the drafts with the rules there are. A
// draft does not overwrite a service's file or its test, which are owned by
// hand once reviewed, unless -force says so.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/turfbuild/turf-watcher-aws/watcher/service"
)

func main() {
	provider := flag.String("provider", "", "a checkout of terraform-provider-aws")
	models := flag.String("models", "", "a checkout of github.com/aws/api-models-aws")
	repo := flag.String("repo", "../..", "this repository")
	out := flag.String("out", "", "where to write the drafts; empty writes none")
	packages := flag.String("packages", "", "the provider's service packages, separated by commas")
	onlyNew := flag.Bool("only-new", false, "draft only the types that no rule, reason or list covers")
	calibrate := flag.Bool("calibrate", false, "compare the drafts with the rules of the same services")
	debug := flag.String("debug", "", "print what the provider's source says of this type")
	force := flag.Bool("force", false, "overwrite a service's file and its test if they are there")
	flag.Parse()
	if *provider == "" || *models == "" || *packages == "" {
		flag.Usage()
		os.Exit(2)
	}

	cfg := config{provider: *provider, models: *models, repo: *repo, packages: *packages, onlyNew: *onlyNew, debug: *debug}
	drafts, identities, err := draftAll(cfg)
	if err != nil {
		log.Fatal(err)
	}
	version := providerVersion(*provider)
	for _, d := range drafts {
		for _, n := range d.Notes {
			log.Printf("%s: %s", d.Name, n)
		}
		if *out == "" {
			continue
		}
		src, err := d.source(version)
		if err != nil {
			log.Fatalf("%s: %v", d.Name, err)
		}
		test, err := d.test()
		if err != nil {
			log.Fatalf("%s test: %v", d.Name, err)
		}
		files := map[string][]byte{filepath.Join(*out, d.Name+".go"): src, filepath.Join(*out, d.Name+"_test.go"): test}
		for path := range files {
			if _, err := os.Stat(path); err == nil && !*force {
				log.Fatalf("%s is there; -force overwrites it", path)
			}
		}
		for path, b := range files {
			if err := writeNew(path, b, *force); err != nil {
				log.Fatal(err)
			}
		}
	}
	if *calibrate {
		compare(drafts, identities)
	}
}

// writeNew writes a file that is not there yet, or any file when force is
// set.
func writeNew(path string, b []byte, force bool) error {
	flags := os.O_WRONLY | os.O_CREATE | os.O_TRUNC
	if !force {
		flags = os.O_WRONLY | os.O_CREATE | os.O_EXCL
	}
	f, err := os.OpenFile(path, flags, 0o644)
	if err != nil {
		return err
	}
	if _, err := f.Write(b); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}

func readJSON(path string, into any) bool {
	b, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	if err := json.Unmarshal(b, into); err != nil {
		log.Fatalf("%s: %v", path, err)
	}
	return true
}

func providerVersion(provider string) string {
	b, err := os.ReadFile(filepath.Join(provider, "CHANGELOG.md"))
	if err == nil {
		for _, line := range strings.Split(string(b), "\n") {
			if strings.HasPrefix(line, "## ") {
				return "v" + strings.Fields(line)[1]
			}
		}
	}
	return "(unknown version)"
}

// sdkImports are the AWS SDK's service packages that a provider package uses.
func sdkImports(p *pkg) []string {
	seen := map[string]bool{}
	for _, f := range p.files {
		for _, imp := range f.Imports {
			path, _ := strconv.Unquote(imp.Path.Value)
			if rest, ok := strings.CutPrefix(path, "github.com/aws/aws-sdk-go-v2/service/"); ok && !strings.Contains(rest, "/") {
				seen[rest] = true
			}
		}
	}
	return sortedKeys(seen)
}

// primaryService is the one whose name is the package's, or else the one that
// has the most of the package's calls. The provider's elb package is
// elasticloadbalancing's, and it calls EC2 too.
func primaryService(name string, mine []*awsService, resources []*resource) *awsService {
	for _, a := range mine {
		if goName(strings.ToLower(a.model.SDKID)) == name || strings.TrimSuffix(a.model.EventSource, ".amazonaws.com") == name {
			return a
		}
	}
	best, most := mine[0], -1
	for _, a := range mine {
		n := 0
		for _, r := range resources {
			for _, c := range r.Calls {
				if a.model.Operations[c.Op] {
					n++
				}
			}
		}
		if n > most {
			best, most = a, n
		}
	}
	return best
}

func sortedKeys[V any](m map[string]V) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// existing are the calls that the rules of a service with this source have or
// list, or nil if there is none.
func existing(source string) map[string]bool {
	for _, s := range service.All() {
		if s.Source != source {
			continue
		}
		out := map[string]bool{}
		for _, r := range s.Rules {
			for _, c := range slices.Concat(r.Calls, r.GoesWith) {
				out[c] = true
			}
		}
		for _, lists := range []map[string][]string{s.NotMapped, s.Ignored} {
			for _, calls := range lists {
				for _, c := range calls {
					out[c] = true
				}
			}
		}
		return out
	}
	return nil
}

type config struct {
	provider, models, repo, packages, debug string
	onlyNew                                 bool
}

// draftAll drafts the services of the provider's packages.
func draftAll(cfg config) ([]*draft, map[string][]string, error) {
	identities := map[string][]string{}
	if !readJSON(filepath.Join(cfg.repo, "watcher/service/testdata/reference/identities.json"), &identities) {
		return nil, nil, fmt.Errorf("%s: no identities.json", cfg.repo)
	}
	covered := map[string]bool{}
	if cfg.onlyNew {
		for _, s := range service.All() {
			for _, r := range s.Rules {
				covered[r.Type] = true
			}
			for typ := range s.Without {
				covered[typ] = true
			}
		}
	}

	dirs, err := modelDirs(cfg.models)
	if err != nil {
		return nil, nil, err
	}
	names := loadNames(cfg.provider)
	services := map[string]*awsService{} // by model: two APIs may share an event source
	unresolved := map[*awsService]map[string][]string{}
	noIdentity := map[*awsService]map[string][]string{}
	identityTypes := map[*awsService][]string{}

	for _, name := range strings.Split(cfg.packages, ",") {
		p, err := parsePackage(cfg.provider, name, names)
		if err != nil {
			return nil, nil, err
		}
		var mine []*awsService
		for _, sdk := range sdkImports(p) {
			dir, ok := dirs[sdk]
			if !ok {
				log.Printf("%s: no model for the SDK package %s", name, sdk)
				continue
			}
			m, err := loadModel(dir)
			if err != nil {
				return nil, nil, err
			}
			if m.EventSource == "" || m.EventSource == ".amazonaws.com" {
				log.Printf("%s: the model in %s names no event source; skipped", name, dir)
				continue
			}
			a := services[dir]
			if a == nil {
				short := strings.TrimSuffix(m.EventSource, ".amazonaws.com")
				var reference struct{ Writes []string }
				if !readJSON(filepath.Join(cfg.repo, "watcher/service/testdata/reference", short+".json"), &reference) {
					reference.Writes = nil
				}
				a = newAWSService(m, reference.Writes)
				services[dir] = a
				unresolved[a], noIdentity[a] = map[string][]string{}, map[string][]string{}
			}
			mine = append(mine, a)
		}
		if len(mine) == 0 {
			log.Printf("%s: no model of an AWS service that it uses; skipped", name)
			continue
		}
		p.ops, p.allOps, p.inputs = map[string]bool{}, map[string]bool{}, map[string]inputRef{}
		for _, a := range mine {
			for op := range a.writes {
				p.ops[op] = true
			}
			for op := range a.model.Operations {
				p.allOps[op] = true
			}
		}
		resources := p.resources()
		primary := primaryService(name, mine, resources)

		for _, r := range resources {
			// A call that two of the APIs have, as EC2's and ELB's
			// ModifyCapacityReservation, is the package's own API's.
			ordered := append([]*awsService{primary}, mine...)
			byService := map[*awsService][]call{}
			for _, c := range r.Calls {
				for _, a := range ordered {
					if a.model.Operations[c.Op] {
						byService[a] = append(byService[a], c)
						break
					}
				}
			}
			if r.Type == cfg.debug {
				log.Printf("%s: %+v", r.Type, *r)
			}
			identity := identities[r.Type]
			if identity == nil {
				for a, calls := range byService {
					for _, c := range calls {
						if !slices.Contains(noIdentity[a][r.Type], c.Op) {
							noIdentity[a][r.Type] = append(noIdentity[a][r.Type], c.Op)
						}
					}
				}
				continue
			}
			if covered[r.Type] {
				continue
			}
			identityTypes[primary] = append(identityTypes[primary], r.Type)
			for _, n := range r.Notes {
				primary.draft.note(r.Type + ": " + n)
			}
			// A call to another service is noted, not drafted: whether it
			// names this object is for a reviewer of that service.
			for _, a := range mine {
				calls := byService[a]
				if len(calls) == 0 {
					continue
				}
				if a != primary {
					var ops []string
					for _, c := range calls {
						if a.writes[c.Op] && !slices.Contains(ops, c.Op) {
							ops = append(ops, c.Op)
						}
					}
					if len(ops) > 0 {
						slices.Sort(ops)
						primary.draft.note(fmt.Sprintf("%s also calls %s of %s, which this draft does not map.",
							r.Type, strings.Join(ops, ", "), a.model.EventSource))
					}
					continue
				}
				if u := a.add(p, r, identity, calls); len(u) > 0 {
					unresolved[a][r.Type] = append(unresolved[a][r.Type], u...)
				}
			}
		}
	}

	// Two models with one event source, such as both versions of a service,
	// are drafted apart and named after their models: a reviewer merges
	// them into one Service.
	bySource := map[string]int{}
	for _, a := range services {
		if len(a.draft.Service.Rules) > 0 || len(identityTypes[a]) > 0 {
			bySource[a.model.EventSource]++
		}
	}
	var drafts []*draft
	for _, dir := range sortedKeys(services) {
		a := services[dir]
		if len(a.draft.Service.Rules) == 0 && len(identityTypes[a]) == 0 {
			continue
		}
		source := a.model.EventSource
		if bySource[source] > 1 {
			a.draft.Name = goName(filepath.Base(dir))
			a.draft.note(fmt.Sprintf("another API records its calls as %s too: merge the drafts into one Service.", source))
		}
		var accounted map[string]bool
		if cfg.onlyNew {
			accounted = existing(source)
			if accounted != nil {
				a.draft.note("only the types that nothing covers yet: merge these rules into " + a.draft.Name + ".go")
				a.draft.Name += "New"
			}
		}
		a.finish(identityTypes[a], noIdentity[a], unresolved[a], accounted)
		a.global(identities)
		drafts = append(drafts, a.draft)
	}

	return drafts, identities, nil
}
