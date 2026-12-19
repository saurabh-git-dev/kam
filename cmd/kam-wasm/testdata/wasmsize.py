import sys, re, collections
def leb(b, i):
    r = s = 0
    while True:
        x = b[i]; i += 1; r |= (x & 0x7f) << s; s += 7
        if x < 0x80: return r, i
data = open(sys.argv[1], 'rb').read()
i = 8; secs = {}; code = None; names = {}; nimports = 0
while i < len(data):
    sid = data[i]; i += 1; n, i = leb(data, i); start = i; i += n
    key = sid
    if sid == 0:
        ln, j = leb(data, start); nm = data[j:j+ln].decode(); key = 'custom:' + nm
        if nm == 'name':
            k = j + ln
            while k < start + n:
                sub = data[k]; k += 1; sl, k = leb(data, k); e = k + sl
                if sub == 1:
                    cnt, k = leb(data, k)
                    for _ in range(cnt):
                        idx, k = leb(data, k); l2, k = leb(data, k); names[idx] = data[k:k+l2].decode('utf-8', 'replace'); k += l2
                k = e
    if sid == 2:
        cnt, j = leb(data, start)
        for _ in range(cnt):
            for _ in range(2):
                l2, j = leb(data, j); j += l2
            kind = data[j]; j += 1
            if kind == 0: _, j = leb(data, j); nimports += 1
            elif kind == 1: j += 1; fl = data[j]; j += 1; _, j = leb(data, j); j = leb(data, j)[1] if fl & 1 else j
            elif kind == 2: fl = data[j]; j += 1; _, j = leb(data, j); j = leb(data, j)[1] if fl & 1 else j
            elif kind == 3: j += 2
    if sid == 10: code = (start, n)
    secs[key] = secs.get(key, 0) + n
print('sections:', {k: round(v/1e6, 2) for k, v in sorted(secs.items(), key=lambda x: -x[1])})
pk = collections.Counter()
deps = [l.strip() for l in open(sys.argv[3])] if len(sys.argv) > 3 else []
mang = sorted(((re.sub(r'[/\-]', '_', d), d) for d in deps), key=lambda x: -len(x[0]))
cache = {}
def match(nm):
    for m, d in mang:
        if nm.startswith(m + '.'): return d
    return nm.split('.')[0]
if code:
    cnt, j = leb(data, code[0])
    for f in range(cnt):
        sz, j2 = leb(data, j); tot = sz + (j2 - j); j = j2 + sz
        nm = names.get(f + nimports, '?')
        nm = re.sub(r'^[\(\*]+', '', nm)
        p = match(nm)
        pk[p] += tot
top = int(sys.argv[2]) if len(sys.argv) > 2 else 25
mod = collections.Counter()
for p, v in pk.items():
    q = p
    for pre in ('github.com/', 'golang.org/x/', 'google.golang.org/', 'go.opentelemetry.io/', 'gopkg.in/', 'go.yaml.in/'):
        if p.startswith(pre):
            parts = p.split('/'); q = '/'.join(parts[:3]) if pre in ('github.com/', 'golang.org/x/') else '/'.join(parts[:2]); break
    else:
        if p.startswith('kam/internal/'): q = '/'.join(p.split('/')[:4])
        elif '.' not in p.split('/')[0]: q = 'std:' + p.split('/')[0]
    mod[q] += v
print('code bytes by module/area (MB):')
for q, v in mod.most_common(top): print(f'  {v/1e6:6.2f}  {q}')
