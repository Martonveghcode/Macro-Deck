"""Windows-only helpers shared by the idle and command measurements."""
import contextlib
import csv
from datetime import datetime
import hashlib
import http.client
import json
import os
from pathlib import Path
import subprocess
import tempfile
from time import perf_counter as clock
from urllib.parse import urlsplit
import psutil

ROOT = Path(__file__).resolve().parents[1]
EXE = ROOT / 'work' / 'MacroDeckBench.exe'
DEST = ROOT / 'benchmarks' / 'raw-v2'
DEST.mkdir(exist_ok=True)
CORES = psutil.cpu_count()

def spawn(args):
    return subprocess.Popen(args, cwd=ROOT, stdin=subprocess.PIPE, stdout=subprocess.PIPE,
        text=True, encoding='utf-8', creationflags=subprocess.CREATE_NO_WINDOW)

def line(proc, cmd):
    proc.stdin.write(cmd + '\n')
    proc.stdin.flush()
    result = proc.stdout.readline().strip()
    if not result:
        raise RuntimeError(f'missing output from {proc.args[0]}')
    return result

def stop(proc):
    if proc.poll() is None:
        proc.stdin.write('stop\n')
        proc.stdin.flush()
        proc.stdin.close()
    code = proc.wait(timeout=12)
    if code != 0:
        raise RuntimeError(f'{proc.args[0]} exited with code {code}')

class Deck:
    def __init__(self, path):
        self.start = clock()
        # Always use the reference deck or a disposable probe profile.
        # A saved personal profile may enable live actions or use different slots.
        self.proc = spawn([EXE, '-open=false','-stdio','-config',path])
        self.mode = self.proc.stdout.readline().strip().split(' | ')
        self.url = self.proc.stdout.readline().strip()
        self.address = urlsplit(self.url)
        if self.address.hostname != '127.0.0.1' or not self.address.fragment:
            raise RuntimeError('No paired loopback listener')
        self.ready_ms = (clock()-self.start)*1000
        self.auth = {'Authorization': 'Bearer '+self.address.fragment}
        self.pid = psutil.Process(self.proc.pid)
    def connect(self):
        return http.client.HTTPConnection('127.0.0.1',self.address.port,timeout=8)
    def stats(self):
        tag, *nums = line(self.proc, 'stats').split()
        assert tag == 'STATS'
        return list(map(int,nums))

@contextlib.contextmanager
def deck(path=None, live=False):
    if path is None:
        # Isolate benchmark runs from the shipping live default and personal settings.
        (ROOT/'work').mkdir(exist_ok=True)
        with tempfile.TemporaryDirectory(dir=ROOT/'work') as folder:
            path = Path(folder)/'benchmark.local.json'
            profile = json.loads((ROOT/'config'/'deck.json').read_text(encoding='utf-8'))
            path.write_text(json.dumps(dict(profile, live=False)), encoding='utf-8')
            with deck(path, live=live) as app:
                yield app
        return
    app = Deck(path)
    try:
        if ('LIVE' if live else 'DRY RUN') not in app.mode:
            raise RuntimeError('unexpected execution mode')
        yield app
    finally:
        stop(app.proc)

def writer(file, fields):
    w = csv.DictWriter(file,fieldnames=fields.split())
    w.writeheader()
    return w

def resources(processes):
    uss = private = threads = handles = rss = 0
    times = {}
    for p in processes:
        try:
            with p.oneshot():
                t = p.cpu_times()
                mem = p.memory_full_info()
                count = p.num_threads()
                h = p.num_handles()
            times[p.pid] = t.user + t.system
            uss += mem.uss
            rss += mem.rss
            private += mem.private
            threads += count
            handles += h
        except psutil.NoSuchProcess:
            continue
    return dict(uss=uss,private=private,rss=rss,handles=handles,threads=threads,processes=len(times)),times

def cpu_percent(now, previous, dt):
    return sum(max(0,t-previous.get(pid,t)) for pid,t in now.items())*100 / (dt*CORES)

fields = ('timestamp elapsed_s phase phase_s interval_s uss private rss handles threads goroutines cpu_pct '
          'browser_uss browser_private browser_rss browser_handles browser_threads browser_processes browser_cpu_pct '
          'combined_uss combined_private combined_cpu_pct rx_bytes tx_bytes requests')

class Sampler:
    def __init__(self,app,file,browser=None):
        self.app, self.file, self.browser = app,file,browser
        self.prev = None
    def capture(self,phase,begin):
        now=clock()
        data,times = resources([self.app.pid])
        data.pop('processes')
        procs = self.browser.children(recursive=True) if self.browser else []
        extra,btimes = resources(procs)
        if self.browser and not extra['processes']:
            raise RuntimeError('browser closed early')
        go,rx,tx,req = self.app.stats()
        dt=usage=bu=0
        if self.prev:
            dt=now-self.prev[0]
            usage=cpu_percent(times,self.prev[1],dt)
            bu=cpu_percent(btimes,self.prev[2],dt)
        self.prev=now,times,btimes
        row=dict(timestamp=datetime.now().astimezone().isoformat(timespec='milliseconds'),
            elapsed_s=round(now-self.app.start,5),phase=phase,phase_s=round(now-begin,5),
            interval_s=round(dt,5),**data,goroutines=go,cpu_pct=round(usage,6),
            **{'browser_'+k:v for k,v in extra.items()},browser_cpu_pct=round(bu,6),
            combined_uss=data['uss']+extra['uss'],combined_private=data['private']+extra['private'],
            combined_cpu_pct=round(usage+bu,6),rx_bytes=rx,tx_bytes=tx,requests=req)
        self.file.writerow(row)
        return row

def fingerprint():
    return dict(exe_bytes=EXE.stat().st_size,sha256=hashlib.sha256(EXE.read_bytes()).hexdigest())
