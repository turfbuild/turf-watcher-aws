# Capturing real events

These scripts make the real CloudTrail events that verify a service's rules: they create, change
and destroy a small set of resources in a test account, collect what Event history recorded, scrub
it into `watcher/service/testdata/`, and replay it through the watcher. `CLAUDE.md`, "Verifying a
service with real events", says why each step is there. This is how batches A and B were captured.

Use an account that holds nothing else. Everything here runs against the account in your AWS
credentials and creates real resources. Batch B's 15 services cost about five cents. EKS, RDS,
Aurora and Global Accelerator bill by the hour while they are up, so destroy the same day.

## What is here

- `configs/<service>/main.tf`: one small Terraform config for each service captured so far,
  batch A's 16 and batch B's 15. `phase` is 1 on create and 2 on change, and each config changes
  something with it. Every resource gets the tag `twa-capture`.
- `step.sh <service> create|change|destroy`: runs one step, in a work directory under `run/`, and
  logs its times to `run/times.log`.
- `oob.sh <service>`: out-of-band changes with the AWS CLI, between create and change, for batch B's
  services.
- `wait-for.sh`, `collect.sh`: wait for the last event, then save every write event of the window.
- `scrub.py`, `candidates.py`, `fixtures.py`, `scrub-tree.py`: scrub, look for leftovers, write
  testdata.
- `watchset.py`, `replay.sh`, `check.py`: replay through the watcher and check the signals.
- `leftovers.sh`: what still carries the tag after the teardown.
- `show.py`: the raw events of some sources, one a line, for reading.
- `watcher/service/capture_test.go`: `TestCaptureOutcomes` prints each raw event's outcome and
  objects, and `TestCaptureExpectations` prints a testdata file's expectations for a test.

`env.sh` holds the settings, and each one can be set in the environment instead. They are the work
directory (`CAPTURE_DIR`, default `hack/capture/run`, which git ignores), the region (`us-west-2`),
the regions to collect from (that one and us-east-1), the tag's value (today's date) and the
provider version (6.75.0, the version the rules were built from).

`run/` holds raw, unscrubbed events, Terraform states and logs. **Nothing in it may be committed or
pasted anywhere.** It contains the account ID, addresses and every value AWS assigned. Give each
capture its own directory, such as `CAPTURE_DIR=hack/capture/run/batch-c`, so that its watch set and
events are not mixed with an earlier one's. Keep it under `run/`, or outside the repo: git ignores
only `run/`.

## A capture

Run everything from the repo's root, with the capture's directory exported, such as
`export CAPTURE_DIR=$PWD/hack/capture/run/batch-c`.

1. **Write a config** for each service in `configs/<service>/main.tf`, using the ones there as a
   pattern. Keep it cheap: no jobs, builds or runs, one shard, and REGIONAL scope. Add the service to
   `oob.sh`, with tag calls and one update call that the rules cover. Add its types' prefix to
   `SRC` in `check.py`.
2. **Run each service through its steps, one service at a time.** Parallel runs that share the
   plugin cache have crashed the provider and left resources outside the state.

       hack/capture/step.sh kinesis create
       hack/capture/oob.sh kinesis
       hack/capture/step.sh kinesis change
       hack/capture/step.sh kinesis destroy

   `rds` needs `TF_VAR_db_password=$(openssl rand -hex 16)`. If a step fails, read its log in
   `run/<service>/`, then fix the config and run the step again, or destroy.
3. **Check the teardown.** Run `leftovers.sh`, and each service's own list call, since the tagging
   API lags and misses some kinds.
4. **Collect.** Take the window from `run/times.log`. Wait for the last destroy to show up, which
   takes about three minutes, then collect:

       hack/capture/wait-for.sh us-west-2 DeleteStream 2026-12-20T19:50:00Z
       hack/capture/collect.sh 2026-12-20T19:50:00Z 2026-12-20T20:40:00Z

5. **See what the rules make of it** before writing any testdata:

       CAPTURE_EVENTS=$CAPTURE_DIR/raw-us-west-2.json CAPTURE_OUT=$CAPTURE_DIR/outcomes.tsv \
         go test ./watcher/service -run TestCaptureOutcomes -count=1

   A `no_rule` line, or an object that is wrong, is a rule to fix. Where the real shape differs from
   the model, the real one wins.
6. **Write the testdata.** Make a map of the other values AWS assigned (IDs, random suffixes, client
   tokens), each to a made-up value of the same shape. Keep it as a JSON object **outside the repo**.
   Then:

       python3 -I hack/capture/fixtures.py --map ~/capture-map.json watcher/service/testdata states elasticfilesystem
       python3 -I hack/capture/candidates.py watcher/service/testdata/states.json watcher/service/testdata/elasticfilesystem.json

   `fixtures.py` takes event sources (`states`, `elasticfilesystem`, `application-autoscaling`), not
   config names (`sfn`, `efs`, `appautoscaling`). `candidates.py` lists what still looks assigned. Add
   the real ones to the map and run `fixtures.py` again, until all it lists is made-up values,
   AWS's own public names and constants (managed policy names, a region's ELB or RDS hosted zone), and
   times. On batches A and B it flagged every value that the map needed. When a call was made several times in different shapes,
   `PREFER` in `fixtures.py` picks the one the test should have.
7. **Write the test.** `CAPTURE_EXPECT=states go test ./watcher/service -run TestCaptureExpectations
   -count=1 -v` prints the expectations, for `testEvents`. Check each line against its event, then fill in
   `Seen`. Once the tests pass, run `scrub-tree.py ~/capture-map.json` from the repo's root.
8. **Replay through the watcher**, with a lookback that reaches back past the first step:

       python3 -I hack/capture/watchset.py
       hack/capture/replay.sh 3h
       python3 -I hack/capture/check.py

   It needs a checkout of turf-watcher-go next to this repo, or `TURF_WATCHER_GO`. Each watched
   object should get a signal for its newest change, and nothing outside the watch set should get one.
   `check.py` matches strings, without the rules, so read the events of each `DIFF` line. On batch B,
   9 of the 61 items were `DIFF`, and all 9 were right:
   - most were signals that a rule derives and a string match cannot see, such as `GoesWith`, where
     deleting a Glue database signals its tables;
   - one was a stream's `DeleteStream`, which the stream's resource policy does not watch.
9. **Before committing**, search `git diff` and `git log -p origin/main..` for the real account ID
   and every real value in the map. Expect no hits.
