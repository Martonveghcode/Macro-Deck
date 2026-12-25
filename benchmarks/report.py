"""Rebuild the release report from the measured Windows samples."""
import argparse
import csv
from datetime import datetime
import json
from math import ceil
import os
from pathlib import Path
from statistics import mean, median
from reportlab.lib.colors import HexColor
from reportlab.lib.pagesizes import A4
from reportlab.lib.utils import simpleSplit
from reportlab.pdfbase import pdfmetrics
from reportlab.pdfbase.ttfonts import TTFont
from reportlab.pdfgen.canvas import Canvas
from common import DEST, ROOT, fingerprint

args=argparse.ArgumentParser()
args.add_argument('--draft',action='store_true',help='render the current samples into work during a run')
draft=args.parse_args().draft
report=ROOT/'reports'
report.mkdir(exist_ok=True)
output=ROOT/'work'/'draft.pdf' if draft else report/'Macro-Deck-v2.pdf'
fontdir=Path(os.environ['WINDIR'])/'Fonts'
for name,file in [('Arial','arial.ttf'),('ArialBold','arialbd.ttf')]:
    pdfmetrics.registerFont(TTFont(name,str(fontdir/file)))
env=json.loads((DEST/'environment.json').read_text())
if json.loads((DEST/'actions.json').read_text())!=fingerprint() or env['sha256']!=fingerprint()['sha256']:
    raise ValueError('Measured builds differ from the current release')

def load(name):
    with (DEST/(name+'.csv')).open(newline='',encoding='utf-8-sig') as file:
        return list(csv.DictReader(file))
def subset(rows,name):
    return [r for r in rows if r['phase']==name]
def col(rows,k):
    return [float(r[k]) for r in rows if r[k]!='']
def p95(values):
    return sorted(values)[ceil(.95*len(values))-1]
def avg(rows,k):
    return mean(col(rows,k))
def mb(rows,k='uss'):
    return avg(rows,k)/1e6
def cpu(rows,key='cpu_pct'):
    durations=col(rows,'interval_s')
    return sum(t*v for t,v in zip(durations,col(rows,key)))/sum(durations)
def span(rows,k):
    v=col(rows,k)
    return str(int(v[0])) if min(v)==max(v) else f'{min(v):.0f} - {max(v):.0f}'
def delta(rows,k):
    return int(rows[-1][k])-int(rows[0][k])
def pct(x):
    return '0.0000%' if not x else ('<0.0001%' if x<.0001 else f'{x:.4f}%')
idle=load('idle')
alone,screen=[subset(idle,k) for k in ('backend','connected')]
active=load('active')
dry,exe,opened=[subset(active,k) for k in ('dry','executable','file')]
response=load('latency')
start=load('startup')
reconnect=load('reconnect')
recovery=load('recovery')
batches=subset(recovery,'batch')
if not draft:
    for rows,k in [(alone,'alone'),(screen,'connected')]:
        if float(rows[-1]['phase_s'])+.02<env['sampling'][k]: raise ValueError('Idle run incomplete')
    if len(batches)!=10 or len(subset(recovery,'recovery'))!=12: raise ValueError('Recovery run incomplete')
t0=datetime.fromisoformat(idle[0]['timestamp'])
ack=col(response,'ack_ms')
idle_min=round(float(alone[-1]['phase_s'])/60,1)
screen_min=round(float(screen[-1]['phase_s'])/60,1)
mem_peak=max(col(idle,'uss'))/1e6
idle_cpu=max(cpu(alone),cpu(screen))
run_duration=float(idle[-1]['elapsed_s'])/60
limit_ok=mem_peak<30 and idle_cpu<1 and p95(ack)<50

W,H=A4
L=44
R=W-L
CW=R-L
ink='#17283B'
text='#25394B'
muted='#465D71'
line='#D3DDE2'
teal='#087666'
blue='#2F61A4'
rust='#A64B24'
canvas=Canvas(str(output),pagesize=A4,pageCompression=1)
canvas.setTitle('Macro Deck | Windows performance and implementation')
canvas.setAuthor('Macro Deck engineering')
def label(x,y,s,size=11,bold=False,color=text,align='left',maxw=None):
    s=str(s)
    font='ArialBold' if bold else 'Arial'
    if maxw is not None and pdfmetrics.stringWidth(s,font,size)>maxw+.1:
        raise ValueError(f'Text wider than column: {s} at {x},{y}')
    canvas.setFont(font,size)
    canvas.setFillColor(HexColor(color))
    method={'left':canvas.drawString,'center':canvas.drawCentredString,'right':canvas.drawRightString}[align]
    method(x,H-y,s)

def rule(x1,y1,x2,y2,c=line,w=.7):
    canvas.setStrokeColor(HexColor(c))
    canvas.setLineWidth(w)
    canvas.line(x1,H-y1,x2,H-y2)

def para(y,s,x=L,width=CW,size=11,color=text,leading=15.3):
    parts=simpleSplit(s,'Arial',size,width)
    for part in parts:
        label(x,y,part,size,color=color)
        y+=leading
    if y-leading>H-25:raise ValueError('Page overflow: '+s)
    return y
def title(s,sub):
    label(L,63,s,24,True,ink,maxw=CW)
    return para(90,sub,color=muted)
def heading(y,s):
    label(L,y,s,14,True,ink,maxw=CW)
def table(y,widths,rows,align=(),step=23,size=10.4):
    assert abs(sum(widths)-CW)<.1
    for i,row in enumerate(rows):
        assert len(row)==len(widths)
        x=L
        for j,(value,cell) in enumerate(zip(row,widths)):
            right=j in align
            label(x+cell-3 if right else x+3,y,value,10 if i==0 else size,i==0,teal if i==0 else text,'right' if right else 'left',cell-6)
            x+=cell
        rule(L,y+7,R,y+7,teal if i==0 else line,1 if i==0 else .55)
        y+=step
    return y

def bars(y,items,right=R,x0=L,unit=1):
    for name,value,desc,colr in items:
        label(x0,y,name,10.5,True)
        a,b=x0+139,right-136
        rule(a,y-3,b,y-3,line,7)
        if value:
            rule(a,y-3,a+(b-a)*min(value/unit,1),y-3,colr,7)
        rule(b,y-10,b,y+4,ink,1)
        label(right,y,desc,10.4,False,text,'right',133)
        y+=28

def chart(y,h,series,top,dec=1):
    left,right=L+38,R-6
    end=max(v[0] for _,points,_ in series for v in points)
    limit=max(1,round(end))
    scale=max(end,limit)
    lx=left
    for name,points,color in series:
        rule(lx,y-17,lx+14,y-17,color,2)
        label(lx+19,y-14,name,9.5,color=muted)
        lx+=pdfmetrics.stringWidth(name,'Arial',9.5)+39
    for i in range(5):
        yy=y+h-h*i/4
        rule(left,yy,right,yy)
        label(left-7,yy+3,f'{top*i/4:.{dec}f}',9,color=muted,align='right')
    for i in range(7):
        x=left+(right-left)*i/6
        label(x,y+h+15,f'{limit*i/6:g}' if limit%6==0 else f'{limit*i/6:.1f}',9,color=muted,align='center')
    divider=left+(right-left)*idle_min/scale
    canvas.setDash(2,2)
    rule(divider,y,divider,y+h,muted)
    canvas.setDash()
    for name,points,color in series:
        curve=canvas.beginPath()
        for i,(minute,value) in enumerate(points):
            x=left+(right-left)*minute/scale
            yy=H-y-h+h*value/top
            if i==0:curve.moveTo(x,yy)
            else:curve.lineTo(x,yy)
        canvas.setLineWidth(1.55)
        canvas.setStrokeColor(HexColor(color))
        canvas.drawPath(curve)
    label((left+right)/2,y+h+29,'Elapsed minutes',9,color=muted,align='center')

def points(rows,key,factor=1):
    return [(float(r['elapsed_s'])/60,float(r[key])*factor) for r in rows]
def newpage():
    canvas.showPage()

# Summary
label(L,71,'Macro Deck',30,True,ink)
label(L,98,'Windows performance and implementation report',15,True,teal)
label(L,120,t0.strftime('%d %B %Y')+'   /   '+env['windows']+'   /   x64 release build',11,color=muted)
intro='The release met all three numeric performance targets in this run.' if limit_ok else 'One or more measured values reached or exceeded the engineering targets.'
para(154,intro+f' The backend used {mb(alone):.2f} MB of private working set on average without a browser and {mb(screen):.2f} MB with the dashboard open. Across {len(response):,} commands, 95% of acknowledgements arrived within {p95(ack):.3f} ms.')
heading(225,'Performance against targets')
para(246,'The right edge of each bar represents its target. Shorter bars indicate more headroom.',color=muted)
bars(280,[
    ('Peak idle private RAM',mem_peak/30,f'{mem_peak:.2f} / 30 MB',teal),
    ('Mean idle CPU',idle_cpu,f'{pct(idle_cpu)} / 1%',teal),
    ('p95 acknowledgement',p95(ack)/50,f'{p95(ack):.3f} / 50 ms',teal)])
para(370,'Private RAM here means unique resident pages in the backend process. The CPU figure uses the larger of the two idle phase means. Values close to zero can be smaller than a chart pixel.',color=muted)
heading(430,'Launch and shutdown')
def stats_row(name,v):
    return (name,str(len(v)),f'{median(v):.3f}',f'{p95(v):.3f}',f'{max(v):.3f}')
table(457,[193,53,92,80,CW-418],[('Elapsed time','Trials','Median ms','p95 ms','Peak ms')]+
    [stats_row(name,col(start,key)) for name,key in [('Listener ready','listener_ms'),('First health response','health_ms'),('Graceful exit','shutdown_ms')]],align=(1,2,3,4))
para(565,'Each trial started a new process. Timings include process creation and loopback setup. Startup excludes browser rendering, Spotify discovery and the Home Assistant handshake. Exit was measured from the stop command until the process returned.')
heading(642,'Release scope')
para(667,f'The {env["exe_bytes"]:,}-byte executable embeds the browser assets and the sample deck. It needs a browser and standard Windows components. Node.js, Go and the measurement tools are build or test dependencies only.')
para(732,'The benchmark uses a dry-run copy of the sample deck. The two live test routes launch only the dedicated marker program. The benchmark excludes physical Home Assistant devices, live Spotify commands and image editing.')
newpage()

# Idle behavior
title('Idle memory and CPU',f'One backend ran for {run_duration:.1f} minutes. It ran without a browser for {idle_min:g} minutes, then with Chromium for {screen_min:g} minutes. The dashed line marks the browser connection. The editor window stayed closed.')
heading(142,'Resident private memory in MB')
chart(186,107,[('Backend',points(idle,'uss',1e-6),teal),('Backend and browser',points(screen,'combined_uss',1e-6),blue)],ceil(max(col(idle,'combined_uss'))/1e6/20)*20,0)
heading(361,'CPU as a percentage of the whole machine')
chart(402,105,[('Backend and browser',points(screen,'combined_cpu_pct'),blue),('Backend',points(idle,'cpu_pct'),teal)],max(.04,ceil(max(col(idle,'combined_cpu_pct'))/.04)*.04),2)
heading(577,'Mean memory and sampled CPU')
def resource_row(name,rows,prefix=''):
    return (name,f'{mb(rows,prefix+"uss"):.2f}',f'{mb(rows,prefix+"private"):.2f}',pct(cpu(rows,prefix+'cpu_pct')),pct(max(col(rows,prefix+'cpu_pct'))))
table(604,[164,80,87,87,CW-418],[('Process scope','Private MB','Commit MB','Mean CPU','Peak CPU'),
    resource_row('Backend alone',alone),resource_row('Connected backend',screen),
    resource_row('Chromium process tree',screen,'browser_'),resource_row('Combined',screen,'combined_')],align=(1,2,3,4))
para(737,'Private MB counts unique working set pages. Commit MB counts private bytes, which can include nonresident memory. CPU peaks are interval averages. A zero sample means no measurable increase in Windows process CPU time during that interval.',color=muted)
newpage()

# Command response
title('Command latency','The local driver timed authenticated requests on persistent HTTP connections. An independent reader timestamped the first running event and the final result delivered by SSE.')
heading(146,'Acknowledgement distribution')
step=max(.05,ceil(max(ack)/12*20)/20)
counts=[sum(i*step<=x<(i+1)*step or (i==11 and x==(i+1)*step) for x in ack) for i in range(12)]
assert sum(counts)==len(ack)
h=122
x0,y0=L+28,325
dx=(CW-32)/12
rule(x0,y0,R,y0)
for i,n in enumerate(counts):
    x=x0+i*dx
    if n:
        length=h*n/max(counts)
        canvas.setFillColor(HexColor(blue))
        canvas.rect(x+2,H-y0,dx-4,length,stroke=0,fill=1)
        label(x+dx/2,y0-length-6,f'{n:,}',9.5,True,ink,'center')
    label(x,y0+15,f'{step*i:.2f}',9,color=muted,align='center')
label(x0+12*dx,y0+15,f'{step*12:.2f}',9,color=muted,align='center')
label(L,168,f'Number of requests per {step:.2f} ms interval',10,color=muted)
label((x0+R)/2,360,'Time from POST to complete HTTP 202 response in ms',10,color=muted,align='center')
heading(401,'Request to observed result')
rt=[('Measurement','Trials','Median ms','p95 ms','Peak ms')]
for name,k in [('HTTP health response','health_ms'),('HTTP acknowledgement','ack_ms'),('First SSE update','running_ms')]:
    rt.append(stats_row(name,col(response,k)))
for name,phase in [('Dry run','dry'),('CreateProcessW','executable'),('ShellExecuteExW','file')]:
    data=subset(response,phase)
    rt.append(stats_row(name+' result',col(data,'completion_ms')))
    if phase!='dry':rt.append(stats_row(name+' marker',col(data,'marker_ms')))
table(429,[190,50,91,84,CW-415],rt,align=(1,2,3,4),step=22)
para(651,'The result marks native launch acceptance. The marker is the first time the driver observed a nonempty file written by the test program. This includes process initialization and up to a polling interval plus scheduler delay. Only this test driver checked for a marker.')
para(732,'SSE delivery and the HTTP response use separate connections. A running event can arrive before its acknowledgement. Each percentile uses the nearest rank, including first calls and outliers.',color=muted)
newpage()

# Workload comparison
title('Load and resource stability','The dry-run phase used the dashboard plus an SSE timing reader. The two native phases used the reader and an isolated deck with one test executable. No imported macro ran live.')
heading(146,'Idle and active backend cost')
phases=[('Idle alone',alone),('Dashboard idle',screen),('Dry run',dry),('Executable',exe),('File association',opened)]
label(L+124,173,'Mean private working set (MB)',10,True,muted)
label(L+334,173,'Mean CPU (%)',10,True,muted)
for i,(name,_) in enumerate(phases):
    label(L,197+i*24,name,10.5)
for x,values,formatter,color in [(L+124,[mb(r) for _,r in phases],lambda v:f'{v:.2f}',teal),
                                 (L+334,[cpu(r) for _,r in phases],lambda v:f'{v:.4f}',blue)]:
    for i,v in enumerate(values):
        yy=197+i*24
        rule(x,yy-3,x+119,yy-3,line,6)
        if v:rule(x,yy-3,x+119*v/max(max(values),.0001),yy-3,color,6)
        label(x+127,yy,formatter(v),9.5,color=ink)
heading(333,'Activity and traffic')
activity=[('Workload','Seconds','Peak CPU','Received','Sent','Requests')]
for name,rows in phases:
    activity.append((name,f'{float(rows[-1]["phase_s"]):.1f}',pct(max(col(rows,"cpu_pct"))),
        f'{delta(rows,"rx_bytes"):,}',f'{delta(rows,"tx_bytes"):,}',str(delta(rows,'requests'))))
table(358,[123,64,80,82,74,CW-423],activity,align=(1,2,3,4,5),step=21)
first=screen[0]
para(502,f'Traffic covers loopback HTTP bytes. It excludes the Home Assistant link. Dashboard startup used {int(first["requests"])-int(alone[-1]["requests"])} requests, {int(first["rx_bytes"])-int(alone[-1]["rx_bytes"]):,} bytes received and {int(first["tx_bytes"])-int(alone[-1]["tx_bytes"]):,} sent. The driver issued one health check per command.')
heading(581,'Threads, goroutines and handles')
resource_table=[('Backend phase','Threads','Goroutines','Handles','Peak MB')]
for name,rows in phases:
    resource_table.append((name,span(rows,'threads'),span(rows,'goroutines'),span(rows,'handles'),f'{max(col(rows,"uss"))/1e6:.2f}'))
table(606,[144,78,97,96,CW-415],resource_table,align=(1,2,3,4),step=21)
para(755,'Ranges show observed minima and maxima. Peak MB is the largest sampled private working set. Short-lived probe processes are outside the backend CPU and memory figures.',color=muted)
newpage()

# Recovery, observations
title('Recovery after repeated use','A separate stress run alternated 300 short event streams with 1,500 simulated activations for ten batches. Each batch also opened one persistent event stream to verify both result events.')
heading(142,'Backend after selected batches')
def sample_row(title,r):
    return [title,f'{int(r["requests"]):,}',f'{float(r["uss"])/1e6:.2f}',str(r['threads']),str(r['goroutines']),str(r['handles'])]
samples=[('Point','Requests','Private MB','Threads','Goroutines','Handles'),sample_row('Initial',recovery[0])]
for i,r in enumerate(batches):
    if i in (0,1,3,5,7,9):samples.append(sample_row('Batch '+str(i+1),r))
samples.append(sample_row('After cooldown',recovery[-1]))
table(170,[108,75,82,70,94,CW-429],samples,align=(1,2,3,4,5),step=21.5)
final=recovery[-1]
settled=subset(recovery,'recovery')
cooldown=round(float(final['phase_s'])-float(batches[-1]['phase_s']))
para(383,f'The backend ended the {cooldown}-second cooldown with {final["handles"]} handles and {final["goroutines"]} goroutines. The last five batches ranged from {min(col(batches[-5:],"handles")):.0f} to {max(col(batches[-5:],"handles")):.0f} handles. A separate 1,000-reconnect run ended with {reconnect[-1]["goroutines"]} goroutines and {reconnect[-1]["handles"]} handles after 15 seconds.')
para(452,f'The first sample recorded {recovery[0]["handles"]} handles and {recovery[0]["goroutines"]} goroutines. The last three cooldown samples recorded {span(settled[-3:],"handles")} handles and {span(settled[-3:],"goroutines")} goroutines. A longer run is needed to rule out slow leaks.')
heading(527,'Idle trend')
def trend(rows):
    a=mb(rows[:min(12,len(rows))])
    b=mb(rows[-12:])
    return f'{a:.3f} to {b:.3f} MB'
para(552,f'Comparing the first and last 12 measurements in each phase, mean backend private working set moved from {trend(alone)} without a browser and from {trend(screen)} with the dashboard open. The browser tree moved from {mb(screen[:12],"browser_uss"):.2f} to {mb(screen[-12:],"browser_uss"):.2f} MB.')
heading(639,'Profiling')
para(665,'The optional Go profile includes both a loopback client and the server. Review CPU and heap summaries separately for Windows calls, runtime synchronization, request parsing and other allocation sites. Allocation totals include reclaimed memory.')
para(746,'Compare service times across repeated runs before changing the transport or queue sizes.',color=muted)
newpage()

# System design
title('Implementation architecture','One Windows process serves both browser windows and runs the command engine. It owns the native adapters, profile file and connection to the existing Home Assistant server.')
def node(x,y,width,name,sub,color=teal):
    canvas.setStrokeColor(HexColor(color))
    canvas.setLineWidth(1)
    canvas.roundRect(x,H-y-52,width,52,5,fill=0,stroke=1)
    label(x+width/2,y+21,name,11,True,ink,'center',width-9)
    label(x+width/2,y+38,sub,9.5,False,muted,'center',width-9)
def arrow(x1,y1,x2,y2):
    rule(x1,y1,x2,y2,muted,1)
    dx,dy=(x2-x1),(y2-y1)
    norm=(dx**2+dy**2)**.5
    dx/=norm
    dy/=norm
    for s in (-1,1):
        rule(x2,y2,x2-5*dx+s*3*dy,y2-5*dy-s*3*dx,muted,1)
center=W/2
node(L+105,129,CW-210,'Dashboard and settings','Svelte, TypeScript, CSS and Lucide',blue)
arrow(center-52,181,center-52,218)
arrow(center+52,218,center+52,181)
label(center-62,203,'REST',9.5,color=muted,align='right')
label(center+62,203,'SSE',9.5,color=muted)
node(L+105,218,CW-210,'Go HTTP server','Loopback, origin checks and bearer key')
arrow(center-52,270,center-52,305)
arrow(center+142,305,center+142,270)
node(L,305,136,'Local configuration','KeyWeft and JSON',blue)
node(center-83,305,166,'Macro registry','Timeouts and worker limit')
node(R-136,305,136,'State store','Snapshots and deltas')
arrow(L+136,331,center-83,331)
arrow(center+83,331,R-136,331)
arrow(center-37,357,center-37,384)
rule(center-37,384,L+112,384,muted,1)
arrow(L+112,384,L+112,412)
arrow(center+37,357,center+37,384)
rule(center+37,384,R-112,384,muted,1)
arrow(R-112,384,R-112,412)
arrow(center,357,center,412)
node(L,412,155,'Win32 actions','Launch, open and type')
node(center-78,412,156,'Home Assistant','WebSocket and REST')
node(R-155,412,155,'Windows media','Spotify events and controls')
arrow(R-38,412,R-38,357)
heading(507,'Command and state flow')
para(532,'The browser sends a registered macro ID or a validated Home command. The engine accepts up to three concurrent actions by default and rejects a repeated ID while it runs. The server returns a run number. Each subscriber receives the result over its existing stream.')
para(602,'A single lock orders subscription, snapshot creation and changes. The state store skips unchanged values. Each of up to 16 clients can queue 32 events. Slow clients disconnect and receive a new snapshot when they reconnect.')
heading(680,'Windows integration')
para(706,'The executable embeds the Vite build and a safe default configuration. A dedicated WinRT thread owns session objects and removes event handlers on shutdown. The local browser clock updates at minute boundaries. A cancelled Windows launch may still complete after its deadline.')
newpage()

# Profile
title('Sample profile','The default profile contains example website buttons. Edit the assignments locally with Settings. No personal profile or Home Assistant connection information is bundled.')
shot=ROOT/'work'/'Deck-v2.png'
if not shot.exists():shot=ROOT/'work'/'deck-1340.png'
if shot.exists():
    canvas.drawImage(str(shot),L,H-127-298,width=CW,height=298,preserveAspectRatio=True,anchor='c',mask='auto')
else:
    para(226,'The dashboard image is optional. Run the browser layout test before generating this page to include it.')
heading(463,'Example assignments')
mapping=[('Slot','Label','Action','Icon')]
deck=json.loads((ROOT/'config'/'deck.json').read_text(encoding='utf-8-sig'))
items={m['id']:m for m in deck['macros']}
for i,slot in enumerate(deck['slots'][:12]):
    m=items[slot]
    mapping.append((i+1,m['label'],m['action']['type'].capitalize(),m['icon']))
table(488,[45,150,115,CW-310],mapping,step=19,size=10)
para(752,'Tap an empty slot to add a button. You can import your own icon image, adjust size, zoom and position, or choose a built-in symbol.',color=muted)
newpage()

# New in the PC editor
title('Editing the dashboard','Open Settings and select Layout. The dashboard shows changes as you make them. Use Edit grid to change rows and columns or turn off Snap to grid for free placement.')
image=ROOT/'work'/'Studio.png'
if image.is_file():
    canvas.drawImage(str(image),L,H-137-315,width=322,height=315,preserveAspectRatio=True,anchor='c',mask='auto')
    x=L+340
    label(x,152,'Arrange',12,True,teal)
    para(176,'Drag a tile onto another to swap positions. Drag either highlighted corner to resize a tile. The same controls work for the clock and Spotify.',x=x,width=R-x)
    label(x,298,'Test taps',12,True,teal)
    para(322,'Try the success and failure states without running a macro. Only the paired tab simulates taps in this mode. Other tabs follow the saved execution mode.',x=x,width=R-x)
heading(500,'Saving a profile')
para(526,'Use the plus sign in an empty slot to add a website, Windows application, file, text or Home Assistant command. The Windows file chooser authorizes new local file and application paths. The appearance panel controls colors, spacing, text and clock style.')
para(600,'Save changes validates the draft and compares its revision against the current profile. A successful save updates the local file and publishes a new snapshot. The previous saved profile remains available as a backup. Discarding a draft leaves the last save in effect.')
heading(684,'Checks performed')
para(710,'Chromium tests resized a tile by touch, changed its shape, swapped positions with a mouse and simulated both success and failure. The tests also added website and Home buttons, changed the clock format and verified undo, redo, save, reload and discard on a temporary profile.')
newpage()

# Environment and scope
title('Test conditions and next steps',f'The idle run began on {t0.strftime("%d %B %Y at %H:%M:%S")} local time. Raw samples, profiling summaries and the release fingerprint are stored in benchmarks/raw-v2.')
heading(145,'Test environment')
table(170,[127,CW-127],[
    ('Component','Observed setup'),
    ('Operating system',env['windows']+'  /  '+env['OS']),
    ('Processor',env['cpu'].strip()+f'  /  {env["cores"]} cores, {env["logical"]} logical'),
    ('Usable memory',f'{env["ram"]/2**30:.2f} GiB'),
    ('Runtime','Go 1.27.5, Windows amd64, CGO disabled'),
    ('Frontend','Svelte 5.63.0, TypeScript 5.9.3, Vite 8.4.6, Lucide 1.96.0'),
    ('Browser',f'Headless Chromium {env["chromium"]}, 1340 × 800'),
    ('Measurement',f'Python {env["python"]}, psutil {env["psutil"]}, Playwright 1.58.2'),
    ('Loopback',f'127.0.0.1 on port {env["port"]}.' + (' The default port was in use.' if env['port']==8766 else ''))],step=21.5)
heading(387,'Method and coverage')
para(412,f'Idle counters were sampled every {env["sampling"]["interval"]} seconds. Activity samples were taken roughly once per second. CPU time is divided by elapsed time and {env["logical"]} logical processors. Browser totals include the isolated Chromium tree. Controller processes, existing applications and the Windows file cache are outside the process totals.')
para(495,'Use the test script to verify the build independently. It covers API validation, cancellation, overload, stream recovery, restart behavior, Win32 dispatch and media controls. The optional backup and Home Assistant checks need local setup.')
para(575,'The browser test checks five landscape viewports, touch resizing, screenshot compression and the saved layout. See the latest test output for pass and fail results. Verify the physical size on the intended monitor with a ruler.')
heading(655,'Remaining work')
para(679,'Verify playback with an active Spotify desktop session, test focus transfer with a disposable text editor and check the intended display on physical hardware.')
para(747,'Keep the listener on loopback. Add encrypted transport, device pairing and revocation before exposing any LAN route. Extend the recovery test to several hours before unattended use.',color=muted)
canvas.save()
print(output)
