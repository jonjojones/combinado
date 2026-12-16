"""Adversarial simulation of candidate reputation scores. Synthetic data only."""
import random, math, statistics as st
from collections import defaultdict, Counter

K,M,C = 'kept','missed','contested'   # outcome of one obligor's promise, judged by one beneficiary

def world(seed, N=2400, G=24):
    r = random.Random(seed)
    group = [i%G for i in range(N)]
    members = [[i for i in range(N) if group[i]==g] for g in range(G)]
    p = [r.betavariate(6,1.5) for _ in range(N)]
    disputer = [r.random()<.10 for _ in range(N)]   # contests most of their own misses
    ev = []
    for a in range(N):
        known = r.sample([m for m in members[group[a]] if m!=a],6)+r.sample(range(N),2)
        for _ in range(min(60,int(r.lognormvariate(2.0,.7)))):
            b = r.choice(known)
            if b==a: continue
            if r.random()<p[a]: o = C if r.random()<.02 else K
            else: o = C if r.random()<(.9 if disputer[a] else .2) else M
            ev.append((a,b,o))
    att = {}; n = N
    def new(k=1):
        nonlocal n
        n += k
        return list(range(n-k,n))
    def add(a,b,k=1,o=K): ev.extend([(a,b,o)]*k)
    for rep in range(12):
        a,b = new(2); add(a,b,50); add(b,a,50); att.setdefault('two friends, 50 fakes each',[]).extend([a,b])
        ring = new(8)
        for x in ring:
            for y in ring:
                if x!=y: add(x,y,3)
        att.setdefault('ring of 8',[]).extend(ring)
        t,*s = new(41)
        for x in s: add(t,x,2)
        att.setdefault('40 fake accounts',[]).append(t)
        t,*s = new(61)
        for i,x in enumerate(s):
            add(t,x)
            for j in (1,7,13): add(x,s[(i+j)%60],2)
        att.setdefault('60 fakes that vouch for each other',[]).append(t)
        t,*s = new(31)
        for i,x in enumerate(s):
            add(t,x); add(x,s[(i+1)%30],2)
        for x in r.sample(range(N),3): add(t,x)
        att.setdefault('fake farm + 3 real friends',[]).append(t)
        t = new()[0]
        for x in r.sample(range(N),15): add(t,x)
        att.setdefault('15 real people paid to lie',[]).append(t)
    return r,N,n,group,p,disputer,ev,att

def trust(N,n,ev,seeds):
    adj = [set() for _ in range(n)]
    for a,b,o in ev:
        if o==K: adj[a].add(b); adj[b].add(a)
    t = [0.]*n
    for s in seeds: t[s] = N/len(seeds)
    for _ in range(math.ceil(math.log2(n))):
        u = [0.]*n
        for i,v in enumerate(t):
            if v and adj[i]:
                q = v/len(adj[i])
                for j in adj[i]: u[j]+=q
        t = u
    d = [t[i]/len(adj[i]) if adj[i] else 0 for i in range(n)]
    med = st.median(x for x in d[:N] if x>0)
    return [0 if x<.15*med else min(1,x/med) for x in d]

def by_obligor(ev):
    d = defaultdict(lambda: defaultdict(Counter))
    for a,b,o in ev: d[a][b][o]+=1
    return d

def lower(k,m,z=.84,a=3.,b=1.):
    a+=k; b+=m; s=a+b
    return 100*max(0,a/s-z*math.sqrt(a*b/(s*s*(s+1))))

def naive(d,w):
    out={}
    for a,cps in d.items():
        c=sum(cps.values(),Counter())
        if c[K]+c[M]>=3: out[a]=100*c[K]/(c[K]+c[M])
    return out

def bayes(d,w):
    out={}
    for a,cps in d.items():
        c=sum(cps.values(),Counter())
        if c[K]+c[M]>=3: out[a]=lower(c[K],c[M])
    return out

def layered(d,w,contest=True):
    out={}
    for a,cps in d.items():
        k=m=0; people=0; contested=[]; total=0
        for b,c in cps.items():
            n=c[K]+c[M]+c[C]; unit=w[b]*2*(1-.5**n)/n     # each person can add at most 2 units
            k+=unit*c[K]; m+=unit*c[M]; total+=unit*n
            if w[b]>0 and c[K]+c[M]: people+=1
            if w[b]>0 and c[C]: contested.append(unit*c[C])
        if contest and len(contested)>=3:                 # only a pattern across 3+ people counts
            m+=max(0,sum(contested)-.10*total)
        if people>=3 and k+m>=2: out[a]=lower(k,m)
    return out

def rho(x,y):
    def rk(v):
        o=sorted(range(len(v)),key=v.__getitem__); out=[0]*len(v); i=0
        while i<len(o):
            j=i
            while j+1<len(o) and v[o[j+1]]==v[o[i]]: j+=1
            for q in range(i,j+1): out[o[q]]=(i+j)/2
            i=j+1
        return out
    return st.correlation(rk(x),rk(y))

models={'plain %':naive,'Bayesian':bayes,'layered, disputes free':lambda d,w:layered(d,w,False),'layered, full':layered}
R=defaultdict(list)
for seed in range(20):
    r,N,n,group,p,dis,ev,att=world(seed)
    seeds=[s for g in range(1,24) for s in r.sample([i for i in range(N) if group[i]==g],3)]   # group 0 has none
    w=trust(N,n,ev,seeds); d=by_obligor(ev)
    victims=r.sample([i for i in range(N) if p[i]>.85 and not dis[i]],30)
    lies={1:[],3:[]}
    for v in victims:
        x=r.sample([i for i in range(N) if i!=v],3)
        lies[1]+=[(v,x[0],C)]*10
        lies[3]+=[(v,i,C) for i in x]
    hit={k:by_obligor(ev+l) for k,l in lies.items()}
    for name,f in models.items():
        s=f(d,w); h=[i for i in range(N) if i in s]
        R[name,'accuracy (rank correlation)'].append(rho([s[i] for i in h],[p[i] for i in h]))
        R[name,'honest users with a score %'].append(100*len(h)/N)
        g=[i for i in range(N) if group[i]==0]
        R[name,'  community with no seed %'].append(100*sum(i in s for i in g)/len(g))
        top=sorted(s[i] for i in h)[int(.8*len(h))]
        for k,ids in att.items():
            R[name,'SCORED  '+k].append(100*sum(i in s for i in ids)/len(ids))
            R[name,'TOP 20% '+k].append(100*sum(s.get(i,-1)>=top for i in ids)/len(ids))
        lo=[i for i in h if p[i]<.7]
        for lab,cond in (('serial disputer',True),('admits misses',False)):
            R[name,'unreliable, '+lab+': mean'].append(st.mean(s[i] for i in lo if dis[i]==cond))
        for k in lies:
            s2=f(hit[k],w); b=[i for i in victims if i in s and i in s2]
            R[name,f'damage from {k} false accuser(s)'].append(st.mean(s[i]-s2[i] for i in b))

print(f"{'metric (mean of 20 runs)':52}"+''.join(f'{m:>25}' for m in models))
for key in dict.fromkeys(k for _,k in R):
    print(f'{key:52}'+''.join(f'{st.mean(R[m,key]):25.2f}' for m in models))
