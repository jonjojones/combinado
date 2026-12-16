"""Design B: adding disputes must never change any score."""
import pathlib, random
D = pathlib.Path(__file__).resolve().parent
g = {'__name__':'sim', '__file__': str(D/'sim2.py')}
exec((D/'sim2.py').read_text().split("def run(")[0], g)
C, v2, by = g['C'], g['v2'], g['by_obligor']
changed = up = down = cases = erased = 0
for seed in range(100,120):
    r,N,n,group,p,dis,ev,att = g['world'](seed)
    seeds = [s for x in range(1,24) for s in r.sample([i for i in range(N) if group[i]==x],10)]
    w = g['established'](n,ev,seeds,3); d = by(ev); base = v2(d,w,half=0)
    for a in base:
        for times, who in ((1,1),(5,3)):
            cps = [b for b in d[a] if w[b]][:who]
            one = {a:{b:c.copy() for b,c in d[a].items()}}
            for b in cps: one[a][b][C] += times
            s = v2(one,w,half=0); cases += 1
            if a not in s: erased += 1; changed += 1
            elif abs(s[a]-base[a])>1e-9:
                changed += 1; up += s[a]>base[a]; down += s[a]<base[a]
print(f'cases={cases} changed={changed} up={up} down={down} erased={erased}')
raise SystemExit(1 if changed else 0)
