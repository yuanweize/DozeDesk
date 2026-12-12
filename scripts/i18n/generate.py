#!/usr/bin/env python3
"""Generate embedded dictionaries; --check rejects stale/missing translations."""
import argparse,json,pathlib
root=pathlib.Path(__file__).resolve().parents[2]
a=argparse.ArgumentParser();a.add_argument('--check',action='store_true');check=a.parse_args().check
expected=None
for source,folder in [('messages.tsv','locales'),('cli.tsv','cli-locales')]:
 src=root/'scripts/i18n'/source
 target=root/'internal/dozedesk/assets'/folder
 rows=[x.split('|') for x in src.read_text().splitlines() if x.strip()]
 langs=rows.pop(0)
 assert len(langs)==len(set(langs)) and langs[0]=='en'
 if expected is None:expected=langs
 else:assert langs==expected,'CLI/browser language mismatch'
 assert len({r[0] for r in rows})==len(rows),'duplicate message'
 assert all(len(r)==len(langs) and all(c.strip() for c in r) for r in rows),'missing translation'
 target.mkdir(exist_ok=True)
 for i,lang in enumerate(langs):
  d={r[0]:r[i] for r in rows}
  for k,v in d.items():
   assert ('{n}' in k)==('{n}' in v),(lang,k,'placeholder mismatch')
  content=json.dumps(d,ensure_ascii=False,separators=(',',':'),sort_keys=True)+'\n'
  p=target/(lang+'.json')
  if check:assert p.read_text()==content,(lang,'stale locale')
  else:p.write_text(content)
 assert set(p.stem for p in target.glob('*.json'))==set(langs)
 print(f'PASS: {folder}: {len(langs)} locales × {len(rows)} messages; no missing keys')
