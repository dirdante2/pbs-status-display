// Wiring diagram generator: node plan.cjs [out.svg]
const fs=require('fs'),a=[],ink='#162e44',red='#bc303b',green='#087758',blue='#1464a0',white='#ffffff',gray='#506476'
const box=(x,y,w,h,c=white)=>a.push(['rect',x,y,w,h,c]), t=(x,y,s,n=20,c=ink)=>a.push(['text',x,y,s,n,c]), l=(x,y,u,v,c=ink)=>a.push(['line',x,y,u,v,c]),dot=(x,y,c=ink)=>box(x-5,y-5,10,10,c)
box(0,0,1440,1140,'#eef3f6')
box(0,0,1440,100,ink)
t(40,20,'PBS   /   USB status display',36,white);t(43,66,'WIRING     •     RP2040 ZERO     /     SH1122     /     TIP120',17,white)
t(1040,40,'Mainboard USB 2.0 header',23,white)
box(30,120,1380,470)
box(60,150,360,87,ink);t(79,161,'Internal USB 2.0 header',24,white);t(79,201,'9-pin, e.g. USB_3_4 / USB_5_6',18,white)
l(240,237,240,445);box(60,268,360,50,'#dfeaf1');t(79,280,'USB 2.0 header to USB-C')
box(60,318,360,43,'#dfeaf1');t(79,325,'Direct cable · data + power',18,gray)
l(240,445,480,445)
box(470,150,290,410,ink);t(492,169,'RP2040',26,white);t(492,204,'Zero',26,white);t(484,431,'USB-C',20,white)
box(1090,150,290,410,ink);t(1210,170,'SH1122',26,white);t(1210,212,'256 × 64',20,white);t(1210,248,'4-Wire SPI',19,white)
;['3V3','GND','GP7','GP6','GP5','GP4','GP3'].forEach((p,i)=>{
let y=186+42*i,c=[red,ink,blue,'#804ba1','#b25a06','#087758','#31778b'][i]
t(690,y-14,p,20,white);l(760,y,1090,y,c);dot(760,y,c);dot(1090,y,c);t(1105,y-14,['VCC','GND','SDA','SCL','CS','DC','RES'][i],20,white)
t(848,y-28,['3.3 V','Ground','MOSI / D1','SCK / D0','Chip Select','Data / Command','Reset'][i],17,c)
})
t(490,515,'GP2    GP1    GP0',20,white);t(798,497,'↓  see below',18,gray)
t(60,488,'Powered via USB only.',19);t(60,523,'Wire by the printed pin labels.',18,gray)
t(1105,495,'OLED  ·  2.08 inch',21,white)
for(let i=0;i<2;i++){
let x=30+i*700
box(x,610,680,345)
t(x+24,628,i?'02   Red button LED':'01   Active piezo buzzer',25)
t(x+26,688,i?'3V3':'5V',20,red);l(x+79,702,x+525,702,red)
if(i){box(x+110,679,119,46,'#ffebd4');t(x+131,688,'1 kΩ');t(x+246,670,'red',17,red)}
box(x+297,679,164,46,ink);t(x+310,689,i?'+    LED      −':'+  Buzzer  −',20,white)
l(x+461,702,x+525,702);l(x+525,702,x+525,754)
if(i)t(x+538,707,'black',15)
box(x+405,754,245,122,'#dfeaf1')
t(x+419,760,i?'D  (3)':'C  (2)');t(x+419,802,i?'G  (1)':'B  (1)');t(x+419,841,i?'S  (2)':'E  (3)')
t(x+513,785,'Q'+(i+1),18);t(x+513,815,i?'AO3400A':'TIP120',20)
t(x+26,802,i?'GP0':'GP1',20,blue);l(x+82,815,x+405,815,blue)
box(x+110,792,119,46,'#ffebd4');t(x+131,802,i?'330 Ω':'1 kΩ')
if(i){l(x+310,815,x+310,918);dot(x+310,815,blue);box(x+252,845,116,43,'#ffebd4');t(x+271,855,'100 kΩ',19);dot(x+310,918)}
l(x+525,876,x+525,918);l(x+82,918,x+525,918);t(x+26,904,'GND')
}
box(30,975,1380,78);t(53,998,'03   Push button · NO',23)
t(466,999,'GP2');l(525,1016,810,1016,green);dot(810,1016,green);l(810,1016,903,988);dot(915,1016,green);l(915,1016,1210,1016,green);t(1227,999,'GND')
t(640,985,'green',18,green);t(1040,985,'green',18,green)
t(38,1067,'All 5V, 3V3 and GND connections go to the Zero. Never connect 5V to a GPIO.  •  Functional diagram, not the physical pin order.',19)
t(38,1100,'LED: 1 kΩ is a starting value. TIP120: the metal tab is the collector, insulate it. Active buzzer rated for about 3–5 V.',18,gray)
fs.writeFileSync(process.argv[2]||'wiring.svg','<svg xmlns="http://www.w3.org/2000/svg" width="1440" height="1140" font-family="Arial">'+a.map(([k,x,y,u,v,c])=>k==='text'?'<text x="'+x+'" y="'+(y+v)+'" fill="'+c+'" font-size="'+v+'">'+u.replace(/  +/g,m=>'\u00a0'.repeat(m.length))+'</text>':k==='rect'?'<rect x="'+x+'" y="'+y+'" width="'+u+'" height="'+v+'" fill="'+c+'"/>':'<line x1="'+x+'" y1="'+y+'" x2="'+u+'" y2="'+v+'" stroke="'+c+'" stroke-width="4"/>').join('')+'</svg>')


