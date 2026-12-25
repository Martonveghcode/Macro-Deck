"""Check for residual goroutines and handles after repeated SSE disconnects."""
from time import sleep
import json
from actions import configuration
from common import DEST, Sampler, clock, deck, fields, writer

def reconnect(app):
    conn=app.connect()
    conn.request('GET','/api/events',headers=app.auth)
    res=conn.getresponse()
    try:
        if res.status!=200 or json.loads(res.readline()[6:])['kind']!='snapshot':
            raise RuntimeError('missing resync on connection')
    finally:
        res.close()
        conn.close()

if __name__=='__main__':
    with configuration('dry') as cfg, deck(cfg) as app, (DEST/'reconnect.csv').open('w',newline='') as f:
        sampler=Sampler(app,writer(f,fields))
        start=clock()
        for i in range(11):
            if i:
                for _ in range(100): reconnect(app)
            sleep(.5)
            row=sampler.capture('reconnect',start)
            print(row['requests'],row['goroutines'],row['handles'])
        sleep(15)
        sampler.capture('settled',start)
