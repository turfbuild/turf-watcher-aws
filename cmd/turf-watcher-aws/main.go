// Command turf-watcher-aws tails the CloudTrail event history of one AWS
// account for the objects that Turf drift sources name, and posts signals,
// resyncs and heartbeats to the Turf engine's turf.Signals endpoint. Every flag
// has an environment variable, so a manifest can configure it with env alone.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/sts"
	"github.com/turfbuild/turf-watcher-go/daemon"
	"github.com/turfbuild/turf-watcher-go/feed"

	"github.com/turfbuild/turf-watcher-aws/watcher/input"
	"github.com/turfbuild/turf-watcher-aws/watcher/match"
	"github.com/turfbuild/turf-watcher-aws/watcher/trail"
)

// version is set at build time.
var version = "dev"

const name = "turf-watcher-aws"

// maxReplay is how far back the watcher ever reads: at the start, and after a
// loss. A day of a busy region is hours of requests.
const maxReplay = 24 * time.Hour

func main() {
	if err := run(context.Background(), os.Args[1:]); err != nil && !errors.Is(err, flag.ErrHelp) {
		fmt.Fprintln(os.Stderr, name+":", err)
		os.Exit(1)
	}
}

type options struct {
	daemon.Options
	flags *daemon.Flags

	sources, providers, own, ignore *[]string
	account                         *string
	lookback, poll, overlap         *time.Duration
}

func parse(args []string) (*options, error) {
	o := &options{flags: daemon.NewFlags(name, version)}
	o.AddFlags(o.flags)
	o.sources = o.flags.List("source", nil, "a drift source this watcher feeds, as registered at the engine (required)")
	o.providers = o.flags.List("provider", []string{"hashicorp/aws"}, "the provider types to watch for, for every source")
	o.own = o.flags.List("own-principals", nil, "callers whose changes are the provider's own, and so are not drift: the ARN of an IAM role (with its path), of one principal, or of an IAM OIDC provider")
	o.account = o.flags.String("account", "", "the AWS account ID watched; empty asks STS whose credentials these are")
	o.lookback = o.flags.Duration("lookback", time.Hour, "how far back to read at the start; at most 24h")
	o.poll = o.flags.Duration("poll", 15*time.Second, "how often each region is read for new events; at least 2s")
	o.overlap = o.flags.Duration("overlap", 15*time.Minute, "how far back each region is read again, every third of it or 5m, for events that CloudTrail delivered late")
	o.ignore = o.flags.List("ignore-events", nil, "calls to ignore although a rule has them, as <event source>:<event name>, such as lambda.amazonaws.com:PublishVersion20150331")
	if err := o.flags.Parse(args); err != nil || o.flags.ShowVersion {
		return o, err
	}
	return o, o.check()
}

func (o *options) check() error {
	if len(*o.sources) == 0 {
		return errors.New("--source is required")
	}
	for _, s := range *o.sources {
		if err := daemon.CheckSource(s); err != nil {
			return err
		}
	}
	if len(*o.providers) == 0 {
		return errors.New("--provider is empty")
	}
	for _, p := range *o.providers {
		if err := daemon.CheckProvider(p); err != nil {
			return err
		}
	}
	for _, p := range *o.own {
		if !strings.HasPrefix(p, "arn:") {
			return fmt.Errorf("--own-principals %q: want an ARN", p)
		}
	}
	if a := *o.account; a != "" && (len(a) != 12 || strings.Trim(a, "0123456789") != "") {
		return fmt.Errorf("--account %q: want the 12 digits of an AWS account ID", a)
	}
	for flag, d := range map[string]time.Duration{"lookback": *o.lookback, "poll": *o.poll, "overlap": *o.overlap} {
		if d <= 0 {
			return fmt.Errorf("--%s: want more than 0", flag)
		}
	}
	// A poll takes one of the requests, of which there is one a second. More
	// often than this, nothing is left to read what the polls could not.
	if *o.poll < 2*time.Second {
		return fmt.Errorf("--poll %v: want at least 2s", *o.poll)
	}
	if *o.lookback > maxReplay {
		return fmt.Errorf("--lookback %v: want at most 24h", *o.lookback)
	}
	for _, s := range *o.ignore {
		if source, event, ok := strings.Cut(s, ":"); !ok || !strings.Contains(source, ".") || event == "" {
			return fmt.Errorf("--ignore-events %q: want <event source>:<event name>, such as lambda.amazonaws.com:PublishVersion20150331", s)
		}
	}
	return nil
}

func run(ctx context.Context, args []string) error {
	o, err := parse(args)
	if err != nil {
		return err
	}
	if o.flags.ShowVersion {
		fmt.Println(name, version)
		return nil
	}
	log, err := o.Logger()
	if err != nil {
		return err
	}
	// The SDK's own chain of credentials. STS needs a region to be asked in;
	// AWS_REGION sets it, and has to outside the aws partition. With --account
	// it is also what says which partition that is.
	cfg, err := config.LoadDefaultConfig(ctx, config.WithDefaultRegion("us-east-1"), config.WithAppID(name))
	if err != nil {
		return fmt.Errorf("the AWS configuration: %w", err)
	}
	reg := daemon.NewRegistry()
	ac := o.accountConfig(cfg)
	ac.Logger, ac.Metrics = log, input.NewMetrics(reg)
	account, err := input.NewAccount(ac)
	if err != nil {
		return err
	}

	// One account, read once, and a feed for each source and provider type.
	tasks := []daemon.Task{{Run: account.Run}}
	metrics := feed.NewMetrics(reg)
	for _, source := range *o.sources {
		client, err := o.Client(source)
		if err != nil {
			return err
		}
		for _, provider := range *o.providers {
			f, err := feed.New(o.Feed(provider, source, log, metrics), client)
			if err != nil {
				return err
			}
			in := account.Input(source, f)
			tasks = append(tasks, daemon.Task{
				Run:   func(ctx context.Context) error { return f.Run(ctx, in) },
				Ready: f.Ready,
			})
		}
	}
	return daemon.Run(ctx, &o.Options, log, reg, tasks...)
}

func (o *options) accountConfig(cfg aws.Config) input.Config {
	identify := input.CallerIdentity(sts.NewFromConfig(cfg))
	if who := *o.account; who != "" {
		// STS would say the partition too. The region to sign in is one of it,
		// and says where the calls to IAM are recorded.
		id := input.Identity{Account: who, Partition: match.PartitionOf(cfg.Region)}
		identify = func(context.Context) (input.Identity, error) { return id, nil }
	}
	return input.Config{
		Tail: trail.Config{
			Client:         trail.Clients(cfg),
			Lookback:       *o.lookback,
			MaxReplay:      maxReplay,
			PollInterval:   *o.poll,
			RereadWindow:   *o.overlap,
			RereadInterval: min(5*time.Minute, *o.overlap/3),
			StaleAfter:     max(time.Minute, 4**o.poll),
		},
		Identify:      identify,
		OwnPrincipals: *o.own,
		Ignore:        *o.ignore,
	}
}
