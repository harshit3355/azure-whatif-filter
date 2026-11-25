"""Write bench/labels.json from the issue text, with the quote that justifies each label.

  python3 bench/make_labels.py issues_raw.json comments_raw.json

Policy (labels come from the issue text only, never from the filter's output):
  noise    the reporter's prose (outside code blocks) says no change or no noise was
           expected, or calls the output a false positive / noise, and does not
           single out lines as real. Every pasted property change of that issue is
           noise. NoEffect ("x") lines are scored as unknown by cmd/bench, because
           what-if already says they have no effect.
  real     a change the reporter says they made or expect (MANUAL below).
  unknown  everything else. Unknown lines are counted, never scored.
"""
import json, re, sys, pathlib

# Issues a rule in rules/rules.yaml was written from (they count as design).
RULE_SOURCES = {363, 364, 365, 366, 367, 368, 369, 394, 425}

# Issue-level and per-path labels that the regex cannot read. Each carries the
# reporter's own words.
MANUAL = {
    425: dict(default='noise', evidence='"the order is not deterministic and sometimes generates changes that are effectively just moving the array elements around for the probes"'),
    208: dict(default='unknown', evidence='reporter: "I expected to see the privateIPAddress change since I removed the explicit property ... but not the `vnetEncryptionSupported` property since (a) I didn\'t change it, and (b) it appears to be read-only"',
              overrides=[dict(path='properties.vnetEncryptionSupported', label='noise', evidence='reporter: not changed by me, read-only'),
                         dict(path='properties.ipConfigurations.0.properties.privateIPAddress', label='real', evidence='reporter: "I expected to see the privateIPAddress change since I removed the explicit property"')]),
    299: dict(default='noise', evidence='reporter adds the tag app: ccc to the disk and says "we will get noise" for the other lines',
              overrides=[dict(path='tags.app', label='real', evidence='reporter added this tag on purpose; "new tag will be added to disk"')]),
}

NOISE_CLAIM = re.compile(
    r"[^.\n]*(expected? no (noise|change)|no noise|(should|would) (show|report|produce|be)[^.\n]{0,40}no ?change|expect(ed)? nothing|"
    r"no changes?\b[^.\n]{0,40}(expected|since|when|re-?deploy)|false positive|noise report|not (been )?modified|"
    r"\bunchanged\b|did(n't| not) change|didn't touch|should(n't| not) (be )?(show|report|mark|list)|incorrectly (show|report|mark))[^.\n]*", re.I)

def load(path):
    t, i, out = open(path, encoding='utf-8').read(), 0, []
    dec = json.JSONDecoder()
    while i < len(t):
        while i < len(t) and t[i].isspace():
            i += 1
        if i >= len(t):
            break
        o, i = dec.raw_decode(t, i)
        out += o
    return out

def main():
    issues = {x['number']: x for x in load(sys.argv[1]) if 'pull_request' not in x}
    comments = {}
    for c in load(sys.argv[2]):
        comments.setdefault(int(c['issue_url'].rsplit('/', 1)[1]), []).append(c)
    root = pathlib.Path(__file__).parent
    labels = {}
    for f in sorted((root / 'corpus').glob('*.txt'), key=lambda p: int(p.stem)):
        n = int(f.stem)
        x = issues[n]
        entry = None
        if n in MANUAL:
            entry = dict(MANUAL[n])
        else:
            prose = re.sub(r'```.*?```', '', (x['title'] + '\n' + (x['body'] or '')).replace('\r', ''), flags=re.S)
            m = NOISE_CLAIM.search(prose)
            if m:
                entry = dict(default='noise', evidence='reporter: "%s"' % re.sub(r'\s+', ' ', m.group(0)).strip()[:200])
        if entry is None:
            entry = dict(default='unknown', evidence='no statement about which lines are spurious')
        for c in comments.get(n, []):
            if c['author_association'] in ('MEMBER', 'OWNER', 'COLLABORATOR') and re.search(r'(noise|fix)\w* (has|have|should|is|was|were)[^.]{0,30}(deployed|rolled|fixed)|fix should be', c['body'], re.I):
                entry['maintainer'] = re.sub(r'\s+', ' ', c['body'])[:160]
                break
        entry['url'] = 'https://github.com/Azure/arm-template-whatif/issues/%d' % n
        if n in RULE_SOURCES:
            entry['rule_source'] = True
        labels[str(n)] = entry
    (root / 'labels.json').write_text(json.dumps({'issues': labels}, indent=1, ensure_ascii=False) + '\n', encoding='utf-8')
    from collections import Counter
    print(Counter(e['default'] for e in labels.values()))

main()
