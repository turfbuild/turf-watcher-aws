"""check.py : per watched item, the events that changed it, read without the watcher's rules, against the signals it got.

Reads $CAPTURE_DIR/watch-set.json, raw-*.json and received.json (from replay.sh). An item is OK when
it got a signal and none of its events is newer than its newest signal; a replay of history
coalesces an object's events, so one signal for the newest is right. extra= lists signals whose
event does not name the item. DIFF is a lead, not a verdict: the reading here is a plain string
match, so read the events of each DIFF before changing a rule.
"""
import collections, datetime, glob, json, os, urllib.parse

here = os.path.dirname(os.path.abspath(__file__))
run = os.environ.get('CAPTURE_DIR', os.path.join(here, 'run'))
ws = json.load(open(os.path.join(run, 'watch-set.json')))[0]['items']
evs = [json.loads(e) for f in sorted(glob.glob(os.path.join(run, 'raw-*.json'))) for e in json.load(open(f))]
evs = [e for e in evs if not e.get('errorCode')]
byid = {e['eventID']: e for e in evs}
rec = json.load(open(os.path.join(run, 'received.json')))
# The event source of each type, by the prefix after aws_; the longest prefix wins.
SRC = {'acm': 'acm', 'api_gateway': 'apigateway', 'autoscaling': 'autoscaling', 'cloudfront': 'cloudfront',
       'cloudwatch_event': 'events', 'cloudwatch_log': 'logs', 'cloudwatch': 'monitoring', 'db_': 'rds', 'rds': 'rds',
       'ecr': 'ecr', 'ecs': 'ecs', 'eks': 'eks', 'lb': 'elasticloadbalancing', 'lambda': 'lambda', 'route53': 'route53',
       'secretsmanager': 'secretsmanager', 'sns': 'sns', 'apigatewayv2': 'apigateway', 'elb': 'elasticloadbalancing',
       'launch_template': 'ec2', 'ec2': 'ec2', 'vpc': 'ec2', 'subnet': 'ec2',
       'appautoscaling': 'autoscaling', 'efs': 'elasticfilesystem', 'kinesis_firehose': 'firehose', 'kinesis': 'kinesis', 'sfn': 'states',
       'glue': 'glue', 'wafv2': 'wafv2', 'backup': 'backup', 'batch': 'batch', 'codebuild': 'codebuild', 'codepipeline': 'codepipeline',
       'cloudtrail': 'cloudtrail', 'ram': 'ram', 'scheduler': 'scheduler', 'globalaccelerator': 'globalaccelerator', 'dynamodb': 'dynamodb',
       'iam': 'iam', 's3': 's3', 'sqs': 'sqs', 'security_group': 'ec2'}
def source(t):
    rest = t[4:]
    for k in sorted(SRC, key=len, reverse=True):
        if rest.startswith(k): return SRC[k]
def strings(x, out):
    if isinstance(x, dict): [strings(v, out) for v in x.values()]
    elif isinstance(x, list): [strings(v, out) for v in x]
    elif isinstance(x, (str, int)): out.add(urllib.parse.unquote(str(x)))
    return out
for e in evs: e['_s'] = strings([e.get('requestParameters'), e.get('responseElements'), e.get('resources')], set())
def toks(ident):
    return [str(v) for a, v in ident.items() if a not in ('account_id', 'region')]
def names(tok):
    # a value, or the last part of an ARN (name, or name in an ARN)
    out = {tok}
    if tok.startswith('arn:'):
        r = tok.split(':', 5)[5]
        out.add(r.split('/')[-1]); out.add(r.split(':')[-1])
    return out
def hit(ident, e):
    ok = True
    for tk in toks(ident):
        ns = names(tk)
        if not any(v in ns or any(v.endswith('/' + n) or v.endswith(':' + n) for n in ns) for v in e['_s']): ok = False
    return ok
sig = collections.defaultdict(list)
for p in rec['posts']:
    for x in p.get('events', []):
        d = x['data']
        if 'resource_type' in d:
            sig[(d['resource_type'], json.dumps({a: v for a, v in d['identity'].items() if a not in ('account_id', 'region')}, sort_keys=True))].append(d['resource_version'])
t = lambda s: datetime.datetime.fromisoformat(s.replace('Z', '+00:00'))
ok = bad = 0
for it in ws:
    ty, ident = it['resource_type'], it['identity']
    k = (ty, json.dumps({a: v for a, v in ident.items() if a not in ('account_id', 'region')}, sort_keys=True))
    src = source(ty)
    if src is None:
        print('SKIP', ty, 'has no event source in SRC')
        continue
    mine = sorted([e for e in evs if e['eventSource'] == src + '.amazonaws.com' and hit(ident, e)], key=lambda e: e['eventTime'])
    got = sig.get(k, [])
    stimes = [t(v.split('/')[0]) for v in got]
    # A replay of history coalesces an object's events: its newest signal must be at its newest event.
    last = mine[-1] if mine else None
    newest = max(got, default='')
    later = [e for e in mine if newest and t(e['eventTime']) > t(newest.split('/')[0]) + datetime.timedelta(seconds=5)]
    extra = [v for v in got if v.split('/')[-1] not in {e['eventID'] for e in mine}]
    status = 'OK  ' if got and not later and not extra else 'DIFF'
    if status == 'OK  ': ok += 1
    else: bad += 1
    print(status, ty, toks(ident)[-1][-50:], 'signals=%d events=%d' % (len(got), len(mine)),
          'newest=' + (byid.get(newest.split('/')[-1], {}).get('eventName', '-') + '@' + newest[11:19] if newest else 'none'),
          '' if not later else 'later=' + str([(e['eventName'], e['eventTime'][11:19]) for e in later]),
          '' if not extra else 'extra=' + str([(byid.get(v.split('/')[-1], {}).get('eventName'), v[11:19]) for v in extra]))
print('items ok', ok, 'diff', bad)
