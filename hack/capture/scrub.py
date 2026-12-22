"""scrub.py [--map MAP.json] RAW.json... : print the scrubbed write events of raw-<region>.json files, one JSON per line.

What it does to every event:
- keeps only the fields the rules and tests read;
- replaces the account the events were recorded in (their recipientAccountId) with 111122223333,
  every IPv4 address outside 192.0.2.0/24 with 192.0.2.99, every IPv6 address outside 2001:db8::/32
  with 2001:db8::99, every email address with user@example.com, and a caller's address with 192.0.2.1;
- turns the configs' names (twa-cap, twa_cap, twacap) into "example";
- hashes the event ID, keeps only the type and account of the caller, and cuts the user agent to
  terraform-provider-aws or aws-cli.

What it cannot know is which other values AWS assigned: IDs, random ARN suffixes, hosted zone IDs.
Put those in a JSON object of real to made-up values of the same shape, outside the repo, and pass
it as --map (or $CAPTURE_MAP). candidates.py lists what still looks assigned.
"""
import hashlib, json, os, re, sys, uuid

KEEP = ['eventID', 'eventTime', 'eventType', 'eventCategory', 'eventSource', 'eventName', 'awsRegion', 'recipientAccountId',
        'readOnly', 'errorCode', 'sourceIPAddress', 'userAgent', 'userIdentity', 'requestParameters', 'responseElements', 'resources']
# The event sources whose additionalEventData the rules read.
ADDITIONAL = ('autoscaling.amazonaws.com', 'ram.amazonaws.com')
FAKE_ACCOUNT = '111122223333'
IP = re.compile(r'\b(?:\d{1,3}\.){3}\d{1,3}\b')
# Kept only when it holds a letter or "::", so that times do not match.
IP6 = re.compile(r'(?<![0-9A-Za-z:])[0-9A-Fa-f]{0,4}(?::[0-9A-Fa-f]{0,4}){2,7}(?![0-9A-Za-z:])')
EMAIL = re.compile(r'[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}')
NAMES = [('twa-capture', 'example-tag'), ('twa-cap', 'example'), ('twacap', 'example'), ('twa_cap', 'example')]


class Scrubber:
    def __init__(self, accounts, mapping=None):
        # Longest first, so a value that contains another is replaced whole.
        pairs = sorted((mapping or {}).items(), key=lambda kv: -len(kv[0]))
        pairs += [(a, FAKE_ACCOUNT) for a in sorted(accounts) if a != FAKE_ACCOUNT]
        self.pairs = pairs + NAMES

    def text(self, s):
        for real, fake in self.pairs:
            s = s.replace(real, fake)
        s = IP.sub(lambda m: m.group(0) if m.group(0).startswith('192.0.2.') else '192.0.2.99', s)
        s = IP6.sub(lambda m: m.group(0) if m.group(0).lower().startswith('2001:db8:') or not ('::' in m.group(0) or re.search('[a-fA-F]', m.group(0))) else '2001:db8::99', s)
        return EMAIL.sub(lambda m: m.group(0) if m.group(0).endswith('example.com') else 'user@example.com', s)

    def walk(self, x):
        if isinstance(x, dict):
            out = {}
            for k, v in x.items():
                if k == 'certificateAuthority':
                    out[k] = {'data': 'EXAMPLE'}
                elif k in ('masterUserPassword', 'password'):
                    out[k] = 'HIDDEN_DUE_TO_SECURITY_REASONS'
                else:
                    out[self.text(k)] = self.walk(v)
            return out
        if isinstance(x, list):
            return [self.walk(v) for v in x]
        if isinstance(x, str):
            return self.text(x)
        return x

    def event(self, e):
        o = {k: e[k] for k in KEEP if k in e}
        o['eventID'] = str(uuid.UUID(hashlib.sha256(e['eventID'].encode()).hexdigest()[:32]))
        ui = e.get('userIdentity') or {}
        if ui.get('type') == 'Root':
            o['userIdentity'] = {'type': 'Root', 'arn': 'arn:aws:iam::%s:root' % FAKE_ACCOUNT, 'accountId': FAKE_ACCOUNT,
                                 'principalId': FAKE_ACCOUNT}
        else:
            o['userIdentity'] = {k: ui[k] for k in ('type', 'invokedBy', 'accountId') if k in ui}
        if e.get('eventSource') in ADDITIONAL and e.get('additionalEventData'):
            o['additionalEventData'] = e['additionalEventData']
        ua = e.get('userAgent') or ''
        o['userAgent'] = 'terraform-provider-aws' if 'HashiCorp' in ua or 'terraform' in ua else ('aws-cli' if ua.startswith('aws-cli') else ua)
        if not str(e.get('sourceIPAddress', '')).endswith('amazonaws.com'):
            o['sourceIPAddress'] = '192.0.2.1'
        return self.walk(o)


def load(files, mapfile=None):
    """The raw events of the files, and a Scrubber for them."""
    events = [json.loads(raw) for f in files for raw in json.load(open(f))]
    mapfile = mapfile or os.environ.get('CAPTURE_MAP')
    mapping = json.load(open(mapfile)) if mapfile else {}
    accounts = {e['recipientAccountId'] for e in events if e.get('recipientAccountId')}
    return events, Scrubber(accounts, mapping)


def main(argv):
    mapfile = None
    if argv[:1] == ['--map']:
        mapfile, argv = argv[1], argv[2:]
    if not argv:
        sys.exit(__doc__)
    events, s = load(argv, mapfile)
    for e in events:
        print(json.dumps(s.event(e)))


if __name__ == '__main__':
    main(sys.argv[1:])
