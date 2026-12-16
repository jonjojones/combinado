"""Second iteration: vouching, dispute pattern rule. Tuned on runs 0-19, reported on unseen runs 100-199."""
import random, statistics as st, importlib.util
from collections import defaultdict, Counter
spec=importlib.util.spec_from_file_location('s1',__import__('pathlib').Path(__file__).with_name('sim.py'))
src=open(spec.origin).read().split("models={")[0]
g=globals(); exec(src,g)

def established(n,ev,seeds,k=3):
    """A voucher counts only after k distinct established people confirmed agreements with them."""
    adj=[set() for _ in range(n)]
    for a,b,o in ev:
        if o==K: adj[a].add(b); adj[b].add(a)
    ok=[False]*n; cnt=[0]*n; q=list(seeds)
    for s in seeds: ok[s]=True
    while q:
        for j in adj[q.pop()]:
            cnt[j]+=1
            if not ok[j] and cnt[j]>=k: ok[j]=True; q.append(j)
    return [1. if x else 0. for x in ok]

def v2(d,w,minp=4,allow=.15,half=.75,share=.25):
    out={}
    for a,cps in d.items():
        k=m=0; people=0; con=[]; tot=0; seen=0
        for b,c in cps.items():
            if not w[b]: continue
            n=c[K]+c[M]+(c[C] if half else 0)     # design B (half=0): disputes are not evidence at all
            if not n: continue
            unit=2*(1-.5**n)/n
            k+=unit*c[K]; m+=unit*c[M]; tot+=unit*n; seen+=1
            if c[K]+c[M]: people+=1
            if c[C]: con.append(unit*c[C])
        if len(con)>=minp and len(con)>=share*seen: m+=half*max(0,sum(con)-allow*tot)
        if people>=3 and k+m>=2: out[a]=lower(k,m)
    return out

def run(runs,per_group,k):
    R=defaultdict(list)
    for seed in runs:
        r,N,n,group,p,dis,ev,att=world(seed)
        t=n; ins=[t+1,t+2,t+3]; n+=34
        for x in [t]+ins:
            for y in r.sample(range(N),5): ev.append((x,y,K))
        for f in range(t+4,t+34):
            ev.append((t,f,K))
            for x in ins: ev.append((f,x,K))
        att['farm vouched by 3 real insiders']=[t]
        seeds=[s for x in range(1,24) for s in r.sample([i for i in range(N) if group[i]==x],per_group)]
        d=by_obligor(ev); w=established(n,ev,seeds,k); w1=trust(N,n,ev,seeds)
        vic=r.sample([i for i in range(N) if p[i]>.85 and not dis[i]],30)
        lies={j:[] for j in (1,3,5)}
        for v in vic:
            x=r.sample([i for i in range(N) if i!=v and w[i]],5)
            lies[1]+=[(v,x[0],C)]*10
            for j in (3,5): lies[j]+=[(v,i,C) for i in x[:j]]
        hit={j:by_obligor(ev+l) for j,l in lies.items()}
        truth=defaultdict(Counter)
        for a,b,o in ev:
            if a<N: truth[a][K if o==K else M]+=1
        for name,f,wt in (('plain %',naive,w1),('v1',layered,w1),('A',v2,w),('B',lambda d,w:v2(d,w,half=0),w)):
            s=f(d,wt); h=[i for i in range(N) if i in s]; top=sorted(s[i] for i in h)[int(.8*len(h))]
            def put(m,v): R[name,m].append(v)
            put('accuracy (rank correlation)',rho([s[i] for i in h],[p[i] for i in h]))
            put('  best possible on same users, no lies',rho([lower(truth[i][K],truth[i][M],0) for i in h],[p[i] for i in h]))
            put('honest users with a score %',100*len(h)/N)
            z=[i for i in range(N) if group[i]==0]; put('  community with no seed %',100*sum(i in s for i in z)/len(z))
            for a,ids in att.items():
                put('SCORED  '+a,100*sum(i in s for i in ids)/len(ids)); put('TOP 20% '+a,100*sum(s.get(i,-1)>=top for i in ids)/len(ids))
            lo=[i for i in h if p[i]<.7]
            put('unreliable, serial disputer: mean',st.mean(s[i] for i in lo if dis[i]))
            put('unreliable, admits misses: mean',st.mean(s[i] for i in lo if not dis[i]))
            put('reliable (p>.9): mean',st.mean(s[i] for i in h if p[i]>.9))
            for j in lies:
                s2=f(hit[j],wt); put(f'damage from {j} false accuser(s)',st.mean(s[i]-s2[i] for i in vic if i in s and i in s2))
    ms=('plain %','v1','A','B')
    print(f"{'runs '+str(runs)+' seeds/group='+str(per_group)+' k='+str(k):62}"+''.join(f'{m:>10}' for m in ms))
    for key in dict.fromkeys(k for _,k in R): print(f'{key:62}'+''.join(f'{st.mean(R[m,key]):10.2f}' for m in ms))
    print()

run(range(0,20),10,3)
run(range(100,200),10,3)
