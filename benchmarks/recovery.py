"""Check whether process resources level off under repeated connect/execute bursts."""
from time import sleep
from actions import configuration, event, request, stream
from reconnect import reconnect
from common import DEST, Sampler, clock, deck, fields, writer

if __name__=='__main__':
    with configuration('dry') as cfg, deck(cfg) as app, (DEST/'recovery.csv').open('w',newline='',buffering=1) as file:
        sampler=Sampler(app,writer(file,fields))
        begin=clock()
        def record(phase):
            d=sampler.capture(phase,begin)
            print(d['phase'],d['requests'],d['uss'],d['threads'],d['goroutines'],d['handles'],flush=True)
        sleep(1)
        record('initial')
        for _ in range(10):
            for i in range(300):
                reconnect(app)
            with stream(app) as events:
                conn=app.connect()
                try:
                    for i in range(1500):
                        ack,body=request(conn,app,'POST','/api/run/search',202)
                        assert event(events,body['run'])[1]=='running'
                        assert event(events,body['run'])[1]=='simulated'
                        sleep(.002)
                finally:
                    conn.close()
            sleep(1)
            record('batch')
        for _ in range(12):
            sleep(15)
            record('recovery')
