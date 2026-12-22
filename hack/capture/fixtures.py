"""fixtures.py TESTDATA SOURCE... : write testdata/<source>.json for each event source from the raw events.

Reads $CAPTURE_DIR/raw-*.json, scrubs them with scrub.py (with --map or $CAPTURE_MAP), and keeps one
event of each call, and of each failed call as "Name failed": a call by the account's own caller
(Root, in a test account) before one by a service. Where a call was made several times in different
shapes, PREFER picks the shape the test should have, and EXTRA writes the extra files a test reads
with testEventFiles. Both hold the choices made for batch B; add yours.

    python3 -I hack/capture/fixtures.py watcher/service/testdata kinesis firehose
"""
import collections, glob, importlib.util, json, os, sys

sys.dont_write_bytecode = True  # a .pyc would carry the local path

here = os.path.dirname(os.path.abspath(__file__))
spec = importlib.util.spec_from_file_location('scrub', os.path.join(here, 'scrub.py'))
scrub = importlib.util.module_from_spec(spec)
spec.loader.exec_module(scrub)


def req(e): return json.dumps(e.get('requestParameters'))
def cli(e): return e['userAgent'] == 'aws-cli'


PREFER = {
 ('elasticfilesystem','TagResource'): lambda e: 'fsap-' in req(e),
 ('elasticfilesystem','UntagResource'): lambda e: ':file-system/' in req(e),
 ('kinesis','TagResource'): lambda e: '/consumer/' in req(e),
 ('kinesis','RemoveTagsFromStream'): lambda e: 'streamARN' in req(e),
 ('states','TagResource'): lambda e: ':activity:' in req(e),
 ('glue','TagResource'): lambda e: ':schema/' in req(e),
 ('glue','UpdateTable'): cli,
 ('wafv2','TagResource'): lambda e: '/ipset/' in req(e),
 ('wafv2','UntagResource'): lambda e: '/ipset/' in req(e),
 ('wafv2','UpdateIPSet'): cli,
 ('backup','TagResource'): lambda e: 'backup-vault:' in req(e),
 ('backup','UntagResource'): lambda e: 'backup-plan:' in req(e),
 ('batch','TagResource'): lambda e: 'job-definition/' in req(e),
 ('batch','UntagResource'): lambda e: 'job-queue/' in req(e),
 ('batch','UpdateJobQueue'): lambda e: 'arn:' in json.dumps(e['requestParameters'].get('jobQueue')),
 ('codebuild','UpdateProject'): lambda e: not cli(e),
 ('codebuild','CreateReportGroup'): lambda e: e['requestParameters']['name'] == 'example-reports',
 ('cloudtrail','StartLogging'): lambda e: 'arn:' in e['requestParameters']['name'],
 ('ram','TagResource'): lambda e: 'permission/' in req(e),
 ('ram','UntagResource'): lambda e: 'permission/' in req(e),
 ('ram','CreateResourceShareAssociation'): lambda e: 'AssociatedResource' in json.dumps(e.get('additionalEventData')),
 ('ram','RemoveResourceShareAssociation'): lambda e: 'DisassociatedResourceArn' in json.dumps(e.get('additionalEventData')),
 ('scheduler','CreateSchedule'): lambda e: 'groupName' in e['requestParameters'],
 ('scheduler','UpdateSchedule'): lambda e: 'groupName' not in e['requestParameters'],
 ('scheduler','DeleteSchedule'): lambda e: 'groupName' in e['requestParameters'],
 ('globalaccelerator','TagResource'): lambda e: 'attachment/' in req(e),
 ('application-autoscaling','RegisterScalableTarget'): lambda e: not cli(e),
}

EXTRA = {
 'ram-principal': ('ram', [('RemoveResourceShareAssociation', lambda e: 'DisassociatedPrincipal' in json.dumps(e.get('additionalEventData')))]),
 'ram-permission': ('ram', [('CreateResourceShareAssociation', lambda e: 'PermissionArn' in json.dumps(e.get('additionalEventData'))),
                    ('RemoveResourceShareAssociation', lambda e: 'PermissionArn' in json.dumps(e.get('additionalEventData')))]),
}


def write(path, chosen):
    with open(path, 'w') as f:
        f.write('[\n' + ',\n'.join(json.dumps(e, separators=(',', ':')) for e in chosen) + '\n]\n')


def main(argv):
    mapfile = None
    if argv[:1] == ['--map']:
        mapfile, argv = argv[1], argv[2:]
    if len(argv) < 2:
        sys.exit(__doc__)
    out, sources = argv[0], argv[1:]
    run = os.environ.get('CAPTURE_DIR', os.path.join(here, 'run'))
    raw, s = scrub.load(sorted(glob.glob(os.path.join(run, 'raw-*.json'))), mapfile)
    evs = sorted((s.event(e) for e in raw), key=lambda e: e['eventTime'])
    by = collections.defaultdict(lambda: collections.defaultdict(list))
    for e in evs:
        src = e['eventSource'].removesuffix('.amazonaws.com')
        # Application Auto Scaling records its calls under autoscaling's event source.
        if src == 'autoscaling' and (e.get('additionalEventData') or {}).get('service') == 'application-autoscaling':
            src = 'application-autoscaling'
        if src not in sources:
            continue
        by[src][e['eventName'] + (' failed' if e.get('errorCode') else '')].append(e)
    for src in sources:
        chosen = []
        for key, group in sorted(by[src].items()):
            root = [e for e in group if e['userIdentity'].get('type') == 'Root'] or group
            p = PREFER.get((src, key))
            pick = next((e for e in root if p(e)), None) if p else root[0]
            if pick is None:
                print('no event of the preferred shape:', src, key)
                pick = root[0]
            chosen.append(pick)
        write(os.path.join(out, src + '.json'), chosen)
        print(src, len(chosen), ' '.join(sorted(by[src])))
    for name, (src, picks) in EXTRA.items():
        if src not in sources:
            continue
        chosen = []
        for call, p in picks:
            e = next((e for e in by[src][call] if p(e)), None)
            if e is None:
                print('no event of the shape', name, 'wants:', src, call)
                continue
            chosen.append(e)
        write(os.path.join(out, name + '.json'), chosen)
        print(name, len(chosen))


if __name__ == '__main__':
    main(sys.argv[1:])
