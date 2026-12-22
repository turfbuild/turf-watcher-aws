# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

Turf watcher for AWS: one process reads the CloudTrail event history of one AWS account and feeds any
number of drift sources registered at the Turf engine. It follows each source's watch set, finds the
API calls that wrote one of its objects, and posts signals to the engine's `turf.Signals` endpoint. The
half that knows no platform is the library
[`turf-watcher-go`](https://github.com/turfbuild/turf-watcher-go): its `feed.Input` is the contract
with `watcher/input`. The README is the user-facing spec and must stay in sync with the code (flags,
values, metrics, covered types, what leaves the account, timing).

Most work here is coverage: rules that map AWS calls to Terraform resource identities, for more
services, and checked against more real events. Most of this file is about that.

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
cluster; its kubeconfig is `.e2e/kubeconfig`. CI runs e2e on every pull request: read every check, not
the end of the list.

## Architecture

- `watcher/trail`: tails event history in a set of regions. Polls, gaps, the re-read for late events,
  dedupe, backoff, health. Knows CloudTrail and no other service.
- `watcher/service`: the rules, one file for each AWS service, named after its event source
  (`states.go` for Step Functions). `service.go` has the types and `Resolve`, from an event to the
  objects it wrote. `fields.go` has the paths and the formats.
- `watcher/match`: the index from type, region and identity to the items of a watch set.
- `watcher/input`: `Account` reads one account for its `Input`s, one for each source. An `Input`
  remembers what it signalled, says what is uncovered, and rewinds the tail after a loss.
- `cmd/turf-watcher-aws`: flags (each with a `TURF_WATCHER_*` variable) and the wiring.
- `internal/fakeaws`: CloudTrail and STS in memory, as a client or over HTTP; `cmd/fake-aws` serves it.

## Where coverage stands

- `watcher/service/testdata/reference/identities.json` is every type that has an identity in the
  provider. The weekly Identities workflow refreshes it, and `TestEveryIdentityIsAccountedFor` fails
  by name on a type that has neither a rule, a reason in a service's `Without`, nor a place in
  `unmapped_test.go`.
- **Unmapped:** `unmapped_test.go` lists the types of the services with no rules yet, by the
  provider's package. They are reported as uncovered, and the engine's sweep finds their changes.
- **Unseen:** a rule with an empty `Seen`, or a service with no `testdata/<source>.json`, rests on the
  provider's source and AWS's models alone. Kafka, Organizations, IAM Identity Center (`sso`),
  Security Hub and OpenSearch Serverless (`aoss`) are unseen as a whole. CloudTrail's event data store
  cannot be seen, because CloudTrail Lake takes no new customers.
- **Seen:** the calls in `Seen` have a real event in testdata from which the rule built an object.

So coverage grows in two ways: map an unmapped service, or verify an unseen one with real events.

## Mapping a service

1. **Draft.** `hack/draft-rules` reads terraform-provider-aws at the version in `identities.json`,
   and AWS's Smithy models (`github.com/aws/api-models-aws`). It writes `<source>.go` and its test,
   and marks what it cannot decide `TODO`, which `TestRulesAreWellFormed` rejects. It never overwrites
   a reviewed file unless given `-force`. Read `CALIBRATION.md` first: it says how far each part of a
   draft can be trusted, and what every batch so far had to fix by hand.
2. **Wire it up.**
   - Add the service to `All`.
   - Take its types out of `unmapped` and `unmappedSources` in `unmapped_test.go`, and put its packages
     in `packages`.
   - Fetch its copy of AWS's list of calls with `hack/service-reference.sh <event source>`. Teach
     `prefix` there an IAM prefix that differs from the event source.
   - Every call that writes must be in a rule, in `NotMapped` (it writes something no rule covers,
     with what) or in `Ignored` (it changes nothing a configuration holds, with why). The tests hold
     you to it.
3. **Review every rule by hand**, against the provider's source (which calls it makes for a type, how
   it builds the ID) and the model (member names, "name or ARN"). Look at the traps below.
4. **Test.** The modelled cases in `<source>_test.go` cover every rule and every form of a value. Rules
   ship with `Seen` empty until real events show them.
5. **Records.** Update the README's list of types and its list of changes that are seen through
   something else, which `TestReadmeListsTheTypes` checks. Then add a section to `CALIBRATION.md`
   with the draft's hit rate and what the review changed.

## Verifying a service with real events

A rule is verified once a real event builds its object. `hack/capture/` holds the scripts and configs
for these steps, and its README shows how to run them. To get real events:

1. **Make them in a test account**, never one that holds anything else.
   - Write one small Terraform config for each service, and tag every resource with one common tag.
     Use the provider version in `identities.json`.
   - Create the resources, change them out of band with the AWS CLI (tags, an update call the rules
     cover), change them with Terraform, then destroy them.
   - Run one service at a time. Parallel runs that share a plugin cache have crashed the provider and
     left resources outside the state.
   - Keep the cost to cents: no jobs, builds or runs, one shard, and REGIONAL scope rather than
     CLOUDFRONT.
2. **Collect** with `aws cloudtrail lookup-events` in every region used, including us-east-1 for IAM.
   Wait until the destroy events show up, which takes about three minutes.
3. **Scrub** before anything goes into testdata. Use account 111122223333 and addresses from
   192.0.2.0/24. Replace every value AWS assigned (IDs, random ARN suffixes, hosted zone IDs) with a
   made-up one of the same shape. Leave no keys, and no names of people or projects. Keep the
   real-to-fake mapping outside the repo. Before committing, search `git log -p` for the real account
   ID and every value in the mapping.
4. **Write `testdata/<source>.json`** (an array of CloudTrail records) and call `testEvents` from
   the test. It checks what each event writes, and that `Seen` names exactly the calls of which a real
   event, one that did not fail, built an object of the rule's type. Failed calls are kept, as
   "Name failed", since they name objects in the same way. Use `testEventFiles` when two APIs share an
   event source and call names, as Auto Scaling and Application Auto Scaling do.
5. **Replay through the watcher.** Run `fake-signals` from turf-watcher-go with a watch set of the
   identities in the Terraform state. Then run `turf-watcher-aws` against it, with a lookback that
   reaches the capture and `--log-level debug`. Each watched object should get a signal for its newest
   change, and nothing outside the set should get one.
6. **Tear down the same day**, and check that nothing is left: with the tagging API in every region,
   and with each service's own list call, since the tagging API lags and misses some kinds.

An event that a rule gets wrong is fixed in the rule, with the real event as its test. Where the real
shape differs from the model, the real one wins.

## The rule model

Rules are plain data: `Rule` and `Service` in `service.go`, the formats in `fields.go`.

- **Paths** start at `request`, `response`, `resources[]`, `account` (the event's account) or
  `additional` (its additionalEventData). `[]` takes each element of a list, and letter case does not
  matter. Attributes of one identity that come from the elements of one list are read element by
  element.
- **A `Format`** reads a value that has a spelling of its own: a name or an ARN, `name:version`, a URL.
  Add one only for a form that AWS documents, and say where it is used. A path from a URL, which
  CloudTrail may record percent-encoded, takes `PathEscaped`. A value in a call's body never does.
- **A rule's own fields:**
  - `Defaults`: an argument a call may leave out, which AWS then takes as a named object (ECS's
    cluster `default`, EventBridge's bus `default`).
  - Read from `account` after the call's own place: an argument that AWS takes as the account's when
    it is left out (Glue's catalog).
  - `Region`: where the call names its object's region when that may not be its own
    (`CreateGlobalCluster`'s source cluster).
  - `When` / `Unless`: which of a call's forms the rule covers.
  - `GoesWith`: calls that name a parent and take the object along. They match every watched object
    that has the attributes the call does name.
- **A service's fields:**
  - `Global`: recorded in the partition's global region.
  - `RecordedIn`: a region of its own, by partition. It wins over `Global` for that partition (Global
    Accelerator in us-west-2; Organizations, Route 53 and CloudFront in cn-northwest-1 in China).
  - `DatedNames`, `Recorded` and `Wrapped` (EC2's XML).
  - `Internal`: events a service sends of what it does by itself, which name their objects only in
    `resources[]` or `additional`.
  - `Identities`: an identity whose attributes have several spellings, or are not what calls name (a
    secret's ARN with its suffix, a queue's URL). It is read with the same formats as the rules. An
    empty entry compares by account alone, for an object an account has one of.
- **`Unnamed`** lists the forms of a call that name nothing a rule can read, each with a reason. A
  form is the place in the event, together with one of: the kind of ARN, the value, or the prefix of
  an ID (`r-` for an Organizations root). A call that builds nothing and matches a form is logged with
  that reason. Any other such call asks the user to report it. If a covered type is missed that way,
  the README's list says so.
- **A call that changes a setting the provider does not manage** still signals the object. The engine
  reads it and finds no drift; a missed signal costs more than an extra read.

## Traps already paid for

- **Tag calls** almost always need an ARN format, and drafts rarely flag one. A format must not read
  another type's ARN as its own: think of versions and aliases, consumers and streams, `fsap-` and
  `fs-`.
- **Names that are also ARNs.** Check every plain path that takes an identifier. The model's pattern
  often accepts an ARN as well (EFS, SQS URLs, Secrets Manager suffixes). Some services keep names in
  lower case (RDS, Glue).
- **CloudTrail's spelling is not always the model's.** A few examples:
  - S3's `bucketName`;
  - Batch's and HTTP APIs' `resource-arn`;
  - EKS's `name`;
  - CodeBuild records a project's ARN in `request.name`;
  - Application Auto Scaling is recorded as `autoscaling.amazonaws.com`, and its TagResource is
    recorded as a read.
- **Where calls are recorded:** IAM in us-east-1, Global Accelerator in us-west-2, WAFv2's CLOUDFRONT
  scope in us-east-1.
- **Wrong pairs.** The provider calls other APIs in passing, from helpers inside a Create or an
  Update. A call a type's code makes is not always a write of that type.
- **Services that record themselves.** Secrets Manager, EventBridge, Step Functions, Glue and RAM
  send events of their own, under the same names or new ones. They belong in `Internal`, and get a
  rule only when they are the only record of a change.

## Constraints

- **Exact rules only.** A rule builds an identity from named fields, and the index compares it. No
  search of an event's values, no match on a part of a name, no fallback but the default that AWS
  documents for an argument left out. What has no rule is reported: a type as uncovered, a call in the
  metric and once in the log. If a case cannot be said exactly in the model, extend the model and say
  how in the pull request. Never approximate.
- **Read-only.** The only AWS calls are `LookupEvents` and `GetCallerIdentity`, and the SDK's own to
  sign in.
- **No content leaves the process.** Requests and responses are never sent, logged or kept past
  matching. `trail.Body` does not print itself, and `additional` is a `Body` too. An error never
  quotes a body.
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
