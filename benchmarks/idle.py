"""Measure a single release process through two continuous idle phases."""
import argparse
import json
import platform
import sys
import winreg
from time import sleep
import psutil
from common import DEST, CORES, Sampler, clock, deck, fields, fingerprint, line, spawn, stop, writer

def registry(path,key):
    with winreg.OpenKey(winreg.HKEY_LOCAL_MACHINE,path) as reg:
        return winreg.QueryValueEx(reg,key)[0]

def sample(app, output, phase, seconds, interval, browser=None):
    sampler=Sampler(app,output,browser)
    start=clock()
    for i in range(0,seconds+1,interval):
        sleep(max(0,start+i*1.0-clock()))
        row=sampler.capture(phase,start)
        if i%60==0 or i==seconds:
            print(phase,round(row['phase_s'],2),'s',row['uss'],'private working set bytes,',row['handles'],'handles', flush=True)

if __name__=='__main__':
    args=argparse.ArgumentParser()
    args.add_argument('--alone',type=int,default=600)
    args.add_argument('--connected',type=int,default=1200)
    args.add_argument('--interval',type=int,default=5)
    args.add_argument('--smoke',action='store_true')
    a=args.parse_args()
    folder=DEST if not a.smoke else DEST.parent.parent/'work'
    if a.smoke: a.alone=a.connected=3; a.interval=1
    assert min(a.alone,a.connected,a.interval)>0 and a.alone%a.interval==a.connected%a.interval==0
    info=dict(**fingerprint(),OS=platform.platform(),windows=registry(r'SOFTWARE\Microsoft\Windows NT\CurrentVersion','ProductName'),
              cpu=registry(r'HARDWARE\DESCRIPTION\System\CentralProcessor\0','ProcessorNameString').strip(),
              cores=psutil.cpu_count(False),logical=CORES,ram=psutil.virtual_memory().total,
              python=sys.version.split()[0],psutil=psutil.__version__,sampling=vars(a))
    with deck() as app, (folder/'idle.csv').open('w',newline='',buffering=1) as file:
        info.update(port=app.address.port,ready_ms=app.ready_ms)
        output=writer(file,fields)
        sample(app,output,'backend',a.alone,a.interval)
        node=spawn(['node','benchmarks/browser.mjs'])
        try:
            info['chromium']=line(node,app.url)
            (folder/'environment.json').write_text(json.dumps(info,indent=2))
            sample(app,output,'connected',a.connected,a.interval,psutil.Process(node.pid))
        finally:
            stop(node)
    print('Clean shutdown',flush=True)
