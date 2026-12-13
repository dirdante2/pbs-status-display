const fs=require('fs'),F=[],X=[0,2,9,11.59,64.79,72,80,98,99.6,101.6],Y=[0,2,5.3,9,16,20.1,25.4]
const at=(p,z)=>[...p,z],tri=(a,b,c,flip=false)=>F.push(flip?[a,c,b]:[a,b,c])
function ring(a,b,flip=false){for(let i=0;i<a.length;i++){let j=(i+1)%a.length;tri(a[i],a[j],b[j],flip);tri(a[i],b[j],b[i],flip)}}
function wall(P,z,h,inward=false){ring(P.map(p=>at(p,z)),P.map(p=>at(p,h)),inward)}
function fan(P,x,y,z,down=false){P.forEach((p,i)=>tri(at(p,z),at(P[(i+1)%P.length],z),[x,y,z],down))}
function rect(x,y,r,t){return [[x,y],[r,y],[r,t],[x,t]]}
function perimeter(x,y,r,t){let p=[];for(let a of X)if(a>=x&&a<r)p.push([a,y]);for(let a of Y)if(a>=y&&a<t)p.push([r,a]);for(let a of [...X].reverse())if(a<=r&&a>x)p.push([a,t]);for(let a of [...Y].reverse())if(a<=t&&a>y)p.push([x,a]);return p}
function annulus(P,x,y,r,z,down=false){
let angles=P.map(([u,v])=>Math.atan2(v-y,u-x)),Q=[],starts=[]
for(let i=0;i<P.length;i++){let a=angles[i],b=angles[(i+1)%P.length];if(b<=a)b+=2*Math.PI;let n=Math.ceil((b-a)*22);starts.push(Q.length)
for(let j=0;j<n;j++){let t=a+(b-a)*j/n;Q.push([x+r*Math.cos(t),y+r*Math.sin(t)])}}
for(let i=0;i<P.length;i++){let a=at(P[i],z),b=at(P[(i+1)%P.length],z),end=starts[i+1]??Q.length
for(let j=starts[i];j<end;j++)tri(a,at(Q[(j+1)%Q.length],z),at(Q[j],z),down)
tri(a,b,at(Q[end%Q.length],z),down)}
return Q}
let bosses=[[2,2,9,9,5,4.95],[2,16,9,25.4,5,20.45],[72,2,80,9,77,4.95],[72,16,80,25.4,77,20.45]]
for(let i=0;i<X.length-1;i++)for(let j=0;j<Y.length-1;j++){
let x=X[i],y=Y[j],p=rect(x,y,X[i+1],Y[j+1])
if(x===11.59&&y>=5.3&&y<20.1||x===80&&y>=2)continue
let rim=x===0||x===99.6||y===0
for(let z of [0,rim?15:2]){
if(z===2&&bosses.some(([l,b,r,t])=>x>=l&&x<r&&y>=b&&y<t))continue
let a=p.map(q=>at(q,z));tri(a[0],a[1],a[2],!z);tri(a[0],a[2],a[3],!z)}}
wall(perimeter(0,0,101.6,25.4),0,2)
wall(perimeter(11.59,5.3,64.79,20.1),0,2,true)
let U=perimeter(0,0,101.6,25.4),i=U.findIndex(([x,y])=>x===99.6&&y===25.4),j=U.findIndex(([x,y])=>x===2&&y===25.4)
U.splice(i+1,j-i-1,...Y.filter(y=>y>=2&&y<25.4).reverse().map(y=>[99.6,y]),...X.filter(x=>x>2&&x<99.6).reverse().map(x=>[x,2]),...Y.filter(y=>y>=2&&y<25.4).map(y=>[2,y]))
wall(U,2,15)
for(let z of [0,2]){let Q=annulus(perimeter(80,2,98,25.4),89,12.7,6.1,z,!z);if(z===0)wall(Q,0,2,true)}
for(let [l,b,r,t,x,y] of bosses){
let Q=annulus(perimeter(l,b,r,t),x,y,2.4,2),H=Q.map(([u,v])=>[x+(u-x)*.85/2.4,y+(v-y)*.85/2.4])
wall(Q,2,6);ring(Q.map(p=>at(p,6)),H.map(p=>at(p,6)));wall(H,2,6,true);fan(H,x,y,2)}
let buf=Buffer.alloc(84+50*F.length),edges=new Map(),vol=0,lo=[Infinity,Infinity,Infinity],hi=[0,0,0]
buf.writeUInt32LE(F.length,80)
function cross(a,b){return a.map((_,i)=>a[(i+1)%3]*b[(i+2)%3]-a[(i+2)%3]*b[(i+1)%3])}
F.forEach((face,i)=>{
let P=face.map(p=>p.map(Math.fround)),[a,b,c]=P,n=cross(b.map((v,j)=>v-a[j]),c.map((v,j)=>v-a[j])),len=Math.hypot(...n)
if(len<1e-8)throw Error('degenerate')
vol+=n.reduce((s,v,j)=>s+v*a[j],0)/6
P.forEach((p,k)=>{let key=p+'>'+P[(k+1)%3];if(edges.has(key))throw Error(key);edges.set(key,1);p.forEach((v,j)=>{lo[j]=Math.min(lo[j],v);hi[j]=Math.max(hi[j],v)})})
;[...n.map(v=>v/len),...P.flat()].forEach((v,k)=>buf.writeFloatLE(v,84+i*50+4*k))})
for(let e of edges.keys())if(!edges.has(e.split('>').reverse().join('>')))throw Error(e)
let expected=2*(101.6*25.4-53.2*14.8-Math.PI*6.1**2)+13*(101.6*2+4*23.4)+16*Math.PI*(2.4**2-.85**2)
console.log({lo,hi,vol,expected,triangles:F.length})
if(Math.abs(vol-expected)>0.3)throw Error('volume')
fs.writeFileSync(process.argv[2]||'front-test-v3.stl',buf)

