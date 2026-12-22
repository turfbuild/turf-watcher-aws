"""watchset.py : write $CAPTURE_DIR/watch-set.json, the identities in the states after create and change.

fake-signals serves it to the watcher as the engine would: every managed resource with an identity,
by type, once.
"""
import glob, json, os

here = os.path.dirname(os.path.abspath(__file__))
run = os.environ.get('CAPTURE_DIR', os.path.join(here, 'run'))
items = {}


def walk(m):
    for r in m.get('resources', []):
        if r['mode'] == 'managed' and r.get('identity'):
            ident = {k: v for k, v in r['identity'].items() if v is not None}
            items[json.dumps([r['type'], ident], sort_keys=True)] = {'resource_type': r['type'], 'identity': ident}
    for c in m.get('child_modules', []):
        walk(c)


for f in sorted(glob.glob(os.path.join(run, '*', 'state[12].json'))):
    try:
        walk(json.load(open(f)).get('values', {}).get('root_module', {}))
    except (OSError, ValueError):
        continue
ws = [{'provider': 'registry.opentofu.org/hashicorp/aws', 'built': True, 'items': list(items.values())}]
json.dump(ws, open(os.path.join(run, 'watch-set.json'), 'w'), indent=1)
print(len(items), 'items')
