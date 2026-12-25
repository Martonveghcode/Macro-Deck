"""Run disposable local configs only. The live config contains exactly one sandbox ID."""
import argparse
import contextlib
import http.client
import json
from queue import Queue
import socket
from threading import Event, Thread
from time import sleep
import psutil
from common import ROOT, DEST, Sampler, clock, deck, fields, fingerprint, line, spawn, stop, writer

sandbox = ROOT/'tests'/'sandbox'
marker = sandbox/'probe.done'
probe = sandbox/'probe.exe'

@contextlib.contextmanager
def configuration(kind):
    if kind=='dry':
        cfg=json.loads((ROOT/'config'/'deck.json').read_text(encoding='utf-8-sig'))
        cfg['live']=False
    else:
        if not probe.is_file() or probe.resolve().parent!=sandbox.resolve():
            raise RuntimeError('build the sandbox probe first')
        cfg=dict(version=1,live=True,workers=1,timeoutMs=5000,profile='Sandbox',
            slots=['probe']+['']*15,macros=[dict(id='probe',label='Test',icon='app',color='#88ccdd',
            action=dict(type=kind,value=str(probe)))])
    with socket.socket() as sock:
        sock.bind(('127.0.0.1',0))
        cfg['port']=sock.getsockname()[1]
    path=ROOT/'work'/'benchmark.local.json'
    with path.open('x') as out:
        json.dump(cfg,out)
    try:
        yield path
    finally:
        path.unlink()

def request(conn,app,method,path,expected):
    conn.request(method,path,headers=app.auth)
    res=conn.getresponse()
    content=res.read()
    end=clock()
    if res.status!=expected:
        raise RuntimeError(f'{path} HTTP {res.status}')
    return end,json.loads(content)

def startup(folder):
    with configuration('dry') as cfg,(folder/'startup.csv').open('w',newline='') as file:
        w=writer(file,'iteration listener_ms health_ms shutdown_ms')
        for i in range(12):
            with deck(cfg) as app:
                conn=app.connect()
                end,_=request(conn,app,'GET','/api/health',200)
                conn.close()
                before=clock()
            w.writerow(dict(iteration=i+1,listener_ms=app.ready_ms,health_ms=(end-app.start)*1000,shutdown_ms=(clock()-before)*1000))

@contextlib.contextmanager
def stream(app):
    conn=app.connect()
    conn.request('GET','/api/events',headers=app.auth)
    res=conn.getresponse()
    if res.status!=200: raise RuntimeError('event stream failed')
    events=Queue()
    stopping=Event()
    def consume():
        try:
            read_frames()
        except (OSError,http.client.IncompleteRead):
            if not stopping.is_set():
                raise
    def read_frames():
        for data in res:
            now=clock()
            if data.startswith(b'data: '):
                frame=json.loads(data[6:])
                if frame['kind'] in ('result','snapshot'):
                    events.put((now,frame))
    thread=Thread(target=consume,daemon=True)
    thread.start()
    try:
        _,frame=events.get(timeout=5)
        assert frame['kind']=='snapshot'
        yield events
    finally:
        stopping.set()
        if conn.sock:
            conn.sock.shutdown(socket.SHUT_RDWR)
        thread.join(timeout=2)
        res.close()
        conn.close()

def event(events,run):
    end,frame=events.get(timeout=5)
    assert frame['kind']=='result' and frame['data']['run']==run
    return end,frame['data']['status']

def phase(cfg,phase_name,resource,latency,count,period):
    live=phase_name!='dry'
    with deck(cfg,live=live) as app, contextlib.ExitStack() as stack:
        node=None
        if not live:
            node=spawn(['node','benchmarks/browser.mjs'])
            stack.callback(stop,node)
            line(node,app.url)
        conn=app.connect()
        stack.callback(conn.close)
        events=stack.enter_context(stream(app))
        sampler=Sampler(app,resource,psutil.Process(node.pid) if node else None)
        begin=clock()
        sampler.capture(phase_name,begin)
        last=begin
        for i in range(count):
            if live: marker.unlink(missing_ok=True)
            name='probe' if live else 'search'
            target=begin+i*period
            if target>clock(): sleep(target-clock())
            health=clock()
            checked,_=request(conn,app,'GET','/api/health',200)
            start=clock()
            ack,payload=request(conn,app,'POST','/api/run/'+name,202)
            running,status=event(events,payload['run'])
            assert status=='running'
            completed,status=event(events,payload['run'])
            if status!=('success' if live else 'simulated'):
                raise RuntimeError(f'{phase_name} action {i} returned {status}')
            seen=''
            if live:
                while True:
                    try:
                        if marker.read_text().isdigit():break
                    except (FileNotFoundError,PermissionError):pass
                    if clock()-start>4: raise RuntimeError('probe marker not observed')
                    sleep(.001)
                seen=(clock()-start)*1000
            latency.writerow(dict(phase=phase_name,iteration=i+1,health_ms=(checked-health)*1000,
                ack_ms=(ack-start)*1000,running_ms=(running-start)*1000,completion_ms=(completed-start)*1000,
                marker_ms=seen,status=status))
            if clock()-last>=1:
                last=clock()
                sampler.capture(phase_name,begin)
        if clock()-last>.05: sampler.capture(phase_name,begin)
        print(phase_name,count,'requests over',round(clock()-begin,3),'seconds', flush=True)
    if live: marker.unlink(missing_ok=True)

if __name__=='__main__':
    args=argparse.ArgumentParser()
    args.add_argument('--smoke',action='store_true')
    smoke=args.parse_args().smoke
    folder=ROOT/'work' if smoke else DEST
    if not smoke:startup(folder)
    with (folder/'active.csv').open('w',newline='') as f1,(folder/'latency.csv').open('w',newline='') as f2:
        res=writer(f1,fields)
        lat=writer(f2,'phase iteration health_ms ack_ms running_ms completion_ms marker_ms status')
        for kind,n,period in [('dry',1501,.02),('executable',41,.25),('file',41,.25)]:
            with configuration(kind) as cfg:
                phase(cfg,kind,res,lat,4 if smoke else n,period)
    (folder/'actions.json').write_text(json.dumps(fingerprint(),indent=2))
    print('Clean shutdown')
