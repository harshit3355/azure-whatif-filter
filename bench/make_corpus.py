"""Rebuild bench/corpus from the public issues of Azure/arm-template-whatif.

  gh api --paginate 'repos/Azure/arm-template-whatif/issues?state=all&per_page=100' > issues_raw.json
  python3 bench/make_corpus.py issues_raw.json

Writes one file per issue that pastes pretty-form what-if output, holding only
the pasted blocks, headed by the issue URL. Labels are kept apart, by hand, in
bench/labels.json.
"""
import json, re, sys, pathlib

RES = re.compile(r'^\s*[~+\-x*=!] +\S*/\S* +\[[^\]]+\]\s*$')
PROP = re.compile(r'^\s*[~+\-x] +[A-Za-z0-9_$][\w$.\[\]-]*:')

def load(path):
    t, i, items = open(path, encoding='utf-8').read(), 0, []
    dec = json.JSONDecoder()
    while i < len(t):
        while i < len(t) and t[i].isspace():
            i += 1
        if i >= len(t):
            break
        o, i = dec.raw_decode(t, i)
        items += o
    return [x for x in items if 'pull_request' not in x]

def blocks(body):
    body = body.replace('\r\n', '\n')
    out = [m.group(1) for m in re.finditer(r'```[^\n]*\n(.*?)```', body, re.S)]
    return [b for b in out if any(RES.match(l) for l in b.split('\n'))]

def main():
    issues = load(sys.argv[1])
    dest = pathlib.Path(__file__).parent / 'corpus'
    dest.mkdir(exist_ok=True)
    n = 0
    for x in sorted(issues, key=lambda x: x['number']):
        bs = [b for b in blocks(x['body'] or '') if any(PROP.match(l) for l in b.split('\n'))]
        if not bs:
            continue
        url = 'https://github.com/Azure/arm-template-whatif/issues/%d' % x['number']
        text = '# %s\n# %s\n\n' % (url, x['title'].strip()) + '\n\n'.join(b.rstrip() for b in bs) + '\n'
        (dest / ('%d.txt' % x['number'])).write_text(text, encoding='utf-8')
        n += 1
    print(n, 'issues written')

main()
