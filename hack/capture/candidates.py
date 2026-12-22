"""candidates.py FILE... : list values in scrubbed events that still look like ones AWS assigned.

FILE is a JSON array of events (testdata) or one event per line (scrub.py's output). It reads
every string but the hashed event IDs and call names, and prints those holding a hex run of 8 or more,
a mixed-case token of 16 or more (client tokens, base64), a run of 10 or more capitals and digits
(zone, distribution and resource IDs), a short ID of lowercase letters and digits, a number of 9 or
more digits, an email address or an IPv6 address,
unless it is one of the made-up shapes testdata already uses (111122223333, 0123456789abcdef, EXAMPLE,
a repeated digit, example.com, 2001:db8::/32).
A hint, not a proof: read what it prints and put the real values in the map.
"""
import json, re, sys

PATTERNS = [
    re.compile(r'(?<![0-9a-f])(?=[0-9a-f]*[0-9])(?=[0-9a-f]*[a-f])[0-9a-f]{8,}(?![0-9a-f])'),
    re.compile(r'(?<![A-Za-z0-9])(?=[A-Za-z0-9]*[a-z])(?=[A-Za-z0-9]*[A-Z])(?=[A-Za-z0-9]*[0-9])[A-Za-z0-9+/=]{16,}'),
    re.compile(r'(?<![0-9])[0-9]{12}(?![0-9])'),
    # Route 53 zone, CloudFront and RDS resource IDs, access key IDs, uppercase hex: capitals and digits.
    re.compile(r'(?<![A-Za-z0-9])(?=[A-Z0-9]*[0-9])(?=[A-Z0-9]*[A-Z])[A-Z0-9]{10,}(?![a-z0-9])'),
    re.compile(r'[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}'),
    # API Gateway, Cognito and other short IDs: lowercase letters and digits, standing alone.
    re.compile(r'(?<![A-Za-z0-9_.-])(?=[a-z0-9]*[0-9])(?=[a-z0-9]*[a-z])[a-z0-9]{6,}(?![A-Za-z0-9_-])'),
    # Prefixed IDs that are not hex: a-gaxj..., cluster-cfis... (EKS associations, RDS endpoints).
    re.compile(r'(?<![A-Za-z0-9])[a-z]{1,10}-(?=[a-z0-9]*[0-9])(?=[a-z0-9]*[a-z])[a-z0-9]{8,}(?![A-Za-z0-9])'),
    # The random suffix Secrets Manager puts on a secret's ARN.
    re.compile(r'(?<=:secret:)[^:"]*-[A-Za-z0-9]{6}(?![A-Za-z0-9])'),
    # Long numbers: subscription, distribution and other numeric IDs.
    re.compile(r'(?<![0-9])[0-9]{9,}(?![0-9])'),
]
# IPv6: runs of hex and colons, kept when they hold a letter or "::", so that times do not match.
IP6 = re.compile(r'(?<![0-9A-Za-z:])[0-9A-Fa-f]{0,4}(?::[0-9A-Fa-f]{0,4}){2,7}(?![0-9A-Za-z:])')
FAKE = re.compile(r'111122223333|444455556666|0123456789|123456789|abcdef|EXAMPLE|([0-9a-fA-F])\1{5,}|@example\.com$|^2001:db8:')
SKIP = {'eventID', 'eventName', 'requestID', 'sharedEventID'}


def strings(x, out, key=None):
    if isinstance(x, dict):
        for k, v in x.items():
            if k not in SKIP:
                strings(v, out, k)
    elif isinstance(x, list):
        for v in x:
            strings(v, out, key)
    elif isinstance(x, str):
        out.append((key, x))


def events(f):
    text = open(f, encoding='utf-8').read()
    try:
        data = json.loads(text)
        return data if isinstance(data, list) else [data]
    except json.JSONDecodeError:
        return [json.loads(line) for line in text.splitlines() if line.strip()]


def main(files):
    if not files:
        sys.exit(__doc__)
    seen = {}
    for f in files:
        for e in events(f):
            out = []
            strings(e, out)
            for key, s in out:
                found = [m.group(0) for p in PATTERNS for m in p.finditer(s)]
                found += [m.group(0) for m in IP6.finditer(s) if '::' in m.group(0) or any(c in 'abcdefABCDEF' for c in m.group(0))]
                for v in found:
                    if not FAKE.search(v):
                        seen.setdefault(v, (f, key, s))
    for v, (f, key, s) in sorted(seen.items()):
        print(v, '\t', f, key, s[:100])


if __name__ == '__main__':
    main(sys.argv[1:])
