import statistics as st
src=open(__import__('pathlib').Path(__file__).with_name('sim2.py')).read().split("def run(")[0]
exec(src,globals())
from collections import defaultdict, Counter

def positive(d,w):
    out={}
    for a,cps in d.items():
        k=0;people=0
        for b,c in cps.items():
            if w[b] and c[K]: k+=2*(1-.5**c[K]); people+=1
        if people>=3: out[a]=k
    return out

designs={
 'A full (disputes can count)':lambda d,w:v2(d,w),
 'B disputes never count':lambda d,w:v2(d,w,half=0),
 'C positive facts only':positive}
R=defaultdict(list)
for seed in range(100,200):
    r,N,n,group,p,dis,ev,att=world(seed)
    seeds=[s for x in range(1,24) for s in r.sample([i for i in range(N) if group[i]==x],10)]
    w=established(n,ev,seeds,3); d=by_obligor(ev)
    vic=r.sample([i for i in range(N) if p[i]>.85 and not dis[i]],30); lie=[]
    for v in vic: lie+=[(v,i,C) for i in r.sample([i for i in range(N) if i!=v and w[i]],5)]
    d2=by_obligor(ev+lie)
    for name,f in designs.items():
        s=f(d,w); s2=f(d2,w); h=[i for i in range(N) if i in s]
        rk=sorted(h,key=s.get); top=rk[int(.7*len(h)):]
        R[name,'accuracy (rank correlation)'].append(rho([s[i] for i in h],[p[i] for i in h]))
        R[name,'top-30% tier: % really unreliable (p<.7)'].append(100*sum(p[i]<.7 for i in top)/len(top))
        R[name,'all scored:   % really unreliable (p<.7)'].append(100*sum(p[i]<.7 for i in h)/len(h))
        pc={i:100*j/len(rk) for j,i in enumerate(rk)}
        bad=[i for i in h if p[i]<.7]
        R[name,'unreliable disputer: mean percentile'].append(st.mean(pc[i] for i in bad if dis[i]))
        R[name,'unreliable admitter: mean percentile'].append(st.mean(pc[i] for i in bad if not dis[i]))
        srt=sorted(s[i] for i in h); import bisect
        R[name,'5 false accusers: percentile points lost'].append(st.mean(100*(bisect.bisect_left(srt,s[i])-bisect.bisect_left(srt,s2[i]))/len(h) for i in vic if i in s and i in s2))
print(f"{'':46}"+''.join(f'{n:>30}' for n in designs))
for key in dict.fromkeys(k for _,k in R): print(f'{key:46}'+''.join(f'{st.mean(R[n,key]):30.2f}' for n in designs))
