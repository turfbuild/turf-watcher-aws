"""show.py SOURCE[,SOURCE...] [NAME] : print the raw events of some event sources, oldest first, one a line.

SOURCE is the event source without .amazonaws.com; NAME keeps the calls whose name contains it.
Reads $CAPTURE_DIR/raw-*.json, which are not scrubbed: read them on screen, never paste them.
"""
import glob, json, os, sys

if len(sys.argv) < 2:
    sys.exit(__doc__)
here = os.path.dirname(os.path.abspath(__file__))
run = os.environ.get('CAPTURE_DIR', os.path.join(here, 'run'))
srcs = sys.argv[1].split(',')
sub = sys.argv[2] if len(sys.argv) > 2 else ''
evs = [json.loads(e) for f in sorted(glob.glob(os.path.join(run, 'raw-*.json'))) for e in json.load(open(f))]
for e in sorted(evs, key=lambda e: e['eventTime']):
    src = e['eventSource'].split('.')[0]
    if src not in srcs or sub not in e['eventName']:
        continue
    ui = e['userIdentity']
    who = str(ui.get('type')) + ':' + str(ui.get('invokedBy') or ui.get('arn', '').split('/')[-1] or '')
    print(e['eventTime'][11:19], e['awsRegion'], src, e['eventName'], e.get('errorCode', ''), who, e.get('userAgent', '')[:20],
          json.dumps(e.get('requestParameters'))[:300], '=>', json.dumps(e.get('responseElements'))[:200],
          json.dumps(e.get('additionalEventData'))[:80])
