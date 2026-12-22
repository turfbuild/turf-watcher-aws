"""scrub-tree.py MAP.json [DIR] : replace every real value of the map in the .json and .go files under DIR (default watcher/).

Run it from the repo's root as a last sweep, after test expectations were written from events
that were scrubbed with an older map. The map stays outside the repo.
"""
import json, os, sys


def main(argv):
    if not argv:
        sys.exit(__doc__)
    mapping = json.load(open(argv[0]))
    pairs = sorted(mapping.items(), key=lambda kv: -len(kv[0]))
    root = argv[1] if len(argv) > 1 else 'watcher'
    for d, _, fs in os.walk(root):
        for f in fs:
            if not (f.endswith('.json') or f.endswith('.go')):
                continue
            p = os.path.join(d, f)
            s = open(p, encoding='utf-8').read()
            t = s
            for real, fake in pairs:
                t = t.replace(real, fake)
            if t != s:
                open(p, 'w', encoding='utf-8').write(t)
                print('scrubbed', p)


if __name__ == '__main__':
    main(sys.argv[1:])
