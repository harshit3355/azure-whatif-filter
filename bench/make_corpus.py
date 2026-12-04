"""Fetch the benchmark's third-party what-if text from its public sources.

The issue corpus (bench/corpus/<issue>.txt, what-if output pasted into issues of
Azure/arm-template-whatif) and one page of the real-change set are not stored in
this repository. bench/manifest.json lists each file: its source (issue URL and
comment id, null meaning the issue body, or a page pinned to a commit) and the
SHA-256 of the file this script writes. From the repository root:

  python3 bench/make_corpus.py                  # fetches from the GitHub API
  python3 bench/make_corpus.py issues_raw.json  # or reads a saved issue dump:
  gh api --paginate 'repos/Azure/arm-template-whatif/issues?state=all&per_page=100' > issues_raw.json

GITHUB_TOKEN, if set, is sent to api.github.com (the issue list needs about five
requests, so it isn't required). Each file holds only the pasted pretty-form
what-if blocks, headed by its source. Every GUID is replaced as the file is
written (see redact), so no subscription, tenant or object ID is stored. A file
whose SHA-256 differs from the manifest (the source was edited) is still written
and reported, and the exit code is 1.
"""
import hashlib
import json
import os
import pathlib
import re
import sys
import urllib.request

ROOT = pathlib.Path(__file__).resolve().parent.parent
API = 'https://api.github.com/repos/Azure/arm-template-whatif'
RES = re.compile(r'^\s*[~+\-x*=!] +\S*/\S* +\[[^\]]+\]\s*$')
PROP = re.compile(r'^\s*[~+\-x] +[A-Za-z0-9_$][\w$.\[\]-]*:')
GUID = re.compile(r'(?<![0-9A-Fa-f])[0-9A-Fa-f]{8}-[0-9A-Fa-f]{4}-[0-9A-Fa-f]{4}-'
                  r'[0-9A-Fa-f]{4}-[0-9A-Fa-f]{12}(?![0-9A-Fa-f])')


def redact(text):
    """Replace each GUID with 00000000-0000-0000-0000-00000000000N, numbered in order of
    first appearance in the file (case-insensitive), so equal GUIDs stay equal and
    different ones stay different."""
    seen = {}
    return GUID.sub(lambda m: '00000000-0000-0000-0000-%012d'
                    % seen.setdefault(m.group(0).lower(), len(seen) + 1), text)


def get(url, raw=False):
    headers = {'User-Agent': 'azure-whatif-filter-bench'}
    if not raw:
        headers['Accept'] = 'application/vnd.github+json'
        if os.environ.get('GITHUB_TOKEN'):
            headers['Authorization'] = 'Bearer ' + os.environ['GITHUB_TOKEN']
    with urllib.request.urlopen(urllib.request.Request(url, headers=headers), timeout=60) as r:
        body = r.read().decode('utf-8')
    return body if raw else json.loads(body)


def load(path):
    """Issues from a `gh api --paginate` dump (concatenated JSON arrays)."""
    t, i, items = open(path, encoding='utf-8').read(), 0, []
    dec = json.JSONDecoder()
    while i < len(t):
        while i < len(t) and t[i].isspace():
            i += 1
        if i >= len(t):
            break
        o, i = dec.raw_decode(t, i)
        items += o
    return items


def fetch_issues():
    items, page = [], 1
    while True:
        batch = get('%s/issues?state=all&per_page=100&page=%d' % (API, page))
        if not batch:
            return items
        items += batch
        page += 1


def blocks(body):
    """Fenced blocks that hold pretty-form what-if output with property changes."""
    body = body.replace('\r\n', '\n')
    out = [m.group(1) for m in re.finditer(r'```[^\n]*\n(.*?)```', body, re.S)]
    out = [b for b in out if any(RES.match(l) for l in b.split('\n'))]
    return [b for b in out if any(PROP.match(l) for l in b.split('\n'))]


def text_of(header, body):
    return header + '\n\n'.join(b.rstrip() for b in blocks(body)) + '\n'


def main():
    manifest = json.loads((ROOT / 'bench' / 'manifest.json').read_text(encoding='utf-8'))
    issues = {x['number']: x for x in (load(sys.argv[1]) if len(sys.argv) > 1 else fetch_issues())}
    bad = 0
    for e in manifest['files']:
        if 'issue' in e:
            x = issues[e['issue']]
            body = get('%s/issues/comments/%d' % (API, e['comment_id']))['body'] if e['comment_id'] else x['body']
            text = text_of('# %s\n# %s\n\n' % (e['url'], x['title'].strip()), body or '')
        else:
            text = text_of('# %s\n# source: %s\n\n' % (e['title'], e['source']), get(e['raw'], raw=True))
        data = redact(text).encode('utf-8')
        dest = ROOT / e['file']
        dest.parent.mkdir(parents=True, exist_ok=True)
        dest.write_bytes(data)
        if hashlib.sha256(data).hexdigest() != e['sha256']:
            bad += 1
            print('changed since the benchmark run:', e['file'], file=sys.stderr)
    print('%d files written, %d differ from bench/manifest.json' % (len(manifest['files']), bad))
    sys.exit(1 if bad else 0)


if __name__ == '__main__':
    main()
