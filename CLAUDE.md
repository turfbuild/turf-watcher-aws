# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

Turf watcher for AWS: one process reads the CloudTrail event history of one AWS account and feeds any
number of drift sources registered at the Turf engine. It follows each source's watch set, finds the
API calls that wrote one of its objects, and posts signals to the engine's `turf.Signals` endpoint. The
half that knows no platform is the library
[`turf-watcher-go`](https://github.com/turfbuild/turf-watcher-go): its `feed.Input` is the contract
with `watcher/input`. The README is the user-facing spec and must stay in sync with the code (flags,
values, metrics, covered types, what leaves the account, timing).

## Commands

```sh
make build    # bin/turf-watcher-aws
make test     # go test ./... -race
make lint     # go vet, gofmt check, golangci-lint (pinned in GNUmakefile)
make bench    # the index over 50,000 items
make chart    # helm lint, kubeconform on the ci/ values files, refusals, no RBAC
make example  # tofu fmt, validate and test of examples/iam-role, against a mock
make teste2e  # hack/e2e.sh: the chart between fake-signals and fake-aws on a throwaway kind cluster
hack/service-reference.sh [--check] [source…]  # refresh, fetch or check the copies of AWS's lists of calls
hack/identities.sh [version|--check]  # refresh or check the copy of the provider's identities
(cd hack/draft-rules && go run . -provider … -models … -packages eks -out ../../watcher/service)
                                      # draft a service's rules; see hack/draft-rules/CALIBRATION.md
```

A single test: `go test ./watcher/input -run TestRestart -count=1`. `KEEP=1 make teste2e` keeps the kind
cluster; its kubeconfig is `.e2e/kubeconfig`.

## Architecture

- `watcher/trail`: tails event history in a set of regions. Polls, gaps, the re-read for late events,
  dedupe, backoff, health. Knows CloudTrail and no other service.
- `watcher/service`: the rules, one file for each AWS service. `service.go` has the types and `Resolve`,
  from an event to the objects it wrote. `fields.go` has the paths and the formats.
- `watcher/match`: the index from type, region and identity to the items of a watch set.
- `watcher/input`: `Account` reads one account for its `Input`s, one for each source. An `Input`
  remembers what it signalled, says what is uncovered, and rewinds the tail after a loss.
- `cmd/turf-watcher-aws`: flags (each with a `TURF_WATCHER_*` variable) and the wiring.
- `internal/fakeaws`: CloudTrail and STS in memory, as a client or over HTTP; `cmd/fake-aws` serves it.

## Adding a resource type or a service

1. Find the identity's attributes in the provider's documentation, and the calls that write the
   resource in AWS's API reference and in the provider's source.
2. Add a `Rule` to the service's file. It is plain data. Say in `Seen` which of its calls have a real
   event in `testdata/<service>.json` that did not fail and from which the rule built an object. An
   event of the call that the rule builds nothing from does not count; one that it does build from
   counts, though the object is of a kind with the same ARN (both kinds of Global Accelerator). The
   rest are drawn from the API's model, and belong in the modelled cases of the test.
3. A value with a spelling of its own (a name, an ARN, `name:version`) takes a `Format`. Add one only
   for a form that AWS documents, and say where it is used.
   What is true of a whole service is a field of `Service`: `Global`, `RecordedIn` (a region of its
   own, as Global Accelerator's us-west-2), `DatedNames`, `Recorded`, `Wrapped` (EC2's XML) and
   `Internal` (events of what a service does by itself, which name their objects only in
   `resources[]` and `additional`, the event's additionalEventData, as RAM's associations do). The shape of an event is not always the API's, so prefer a recorded one to the model.
   An argument that a call may leave out, and that AWS then takes as a named object (ECS's cluster
   `default`, EventBridge's bus `default`), goes into the rule's `Defaults`. One that AWS takes as the
   account's (Glue's catalog) is read from `account`, the account of the event, after the call's own
   place. Attributes of one
   identity that come from the elements of one list are read element by element. An identity whose
   attributes have several spellings, or are not what calls name (a secret's ARN with its suffix, a
   queue's URL), is read through `Service.Identities` with the same formats as the rules.
   A call that in one of its forms names nothing a rule can read (an ARN of a kind that no rule
   reads, say) goes into `Unnamed` as a `Form`: the place in the event, the kind of ARN, the value or
   the prefix of an ID (r- of an Organizations root) that it has there, and the reason. The log asks nobody to report an event of that form, and still
   asks for any other form of the call. If a covered type is missed that way, the README's list of
   changes through something else says so.
4. A new service also goes into `All`, gets its copy of AWS's list of calls with
   `hack/service-reference.sh <event source>` (teach `prefix` there an IAM prefix that differs from
   it), comes out of `unmapped_test.go` (`unmapped` and `unmappedSources`) and into its `packages`, and needs a list of every call that
   writes: in a rule, in `NotMapped` or in `Ignored`, with a reason. The tests hold you to it.
   `hack/draft-rules` drafts the file; its `CALIBRATION.md` says what to check by hand.
5. Scrub events before they go into testdata: account 111122223333, addresses from 192.0.2.0/24, no
   keys, no names of people or projects.

## Constraints

- **Exact rules only.** A rule builds an identity from named fields, and the index compares it. No
  search of an event's values, no match on a part of a name, no fallback but the default that AWS
  documents for an argument left out. What has no rule is
  reported: a type as uncovered, a call in the metric and once in the log.
- **Read-only.** The only AWS calls are `LookupEvents` and `GetCallerIdentity`, and the SDK's own to
  sign in.
- **No content leaves the process.** Requests and responses are never sent, logged or kept past
  matching. `trail.Body` does not print itself. An error never quotes a body.
- **A resource type and an identity name an object.** Several types can share an identity, and each is
  signalled, versioned and covered for itself. Both go back byte for byte; never rebuild an identity.
- **Nothing is skipped silently.** What the tail has not read is a gap that it reads later, and a region
  that is not current makes its items uncovered.
- **An echo carries no resource version.** The engine does not read for an echo, and a version says that
  it did.
- **Uncovered is not absent.** The watcher never says that an object is gone.
- **One `Tail` for an account.** It holds the request limit, and the SDK's retries are off so that every
  request counts.
- **One replica, no RBAC,** and no token for the Kubernetes API.
- **No test calls AWS.**
- **Metric names, flag names and chart values are an interface.**
- **Workflows** pin every action to a full commit SHA with a `# vX.Y.Z` comment. `permissions: {}` sits
  at the top, with grants per job, and checkouts use `persist-credentials: false`. A tool version pinned
  in a workflow, the makefile or a `hack/` script carries a `# renovate:` comment.
- No licence headers in source files; `LICENSE` (Apache-2.0) and `NOTICE` cover the repo.
- This repo is public and standalone. Code, comments and docs describe behaviour. They name no
  downstream consumer, internal project or ticket id.
