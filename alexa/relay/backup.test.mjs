import assert from 'node:assert/strict'
import { createHash, createHmac } from 'node:crypto'
import test from 'node:test'
import { backupResponse } from './backup.mjs'

const pc = {skill:'unit-test', url:'https://test-host.lhr.life'}
const digest = createHash('sha256').update('test registration').digest('hex')
const headers = {signaturecertchainurl:'https://s3.amazonaws.com/echo.api/test.pem', 'signature-256':'test'}
const signed = {verify: async () => {}}
function call(type, forward, overrides = {}, check = signed) {
  const data = {
    context: {System: {application: {applicationId: pc.skill}}},
    request: {type, timestamp:new Date().toISOString(), requestId:'example',
      intent:{name:'ForwardWriteIntent', slots:{instruction:{value:'my list'}}}, ...overrides}
  }
  return backupResponse(Buffer.from(JSON.stringify(data)), headers, pc, forward, digest, check)
}

test('launch validates the envelope without waiting for a tunnel', async () => {
  let count = 0
  const res = await call('LaunchRequest', assert.fail, {}, {verify: async () => { count++ }})
  const {response} = await res.json()
  assert.equal(count, 1)
  assert.equal(response.outputSpeech.text, 'What should I send to your computer?')
  assert.equal(response.directives[0].slotToElicit, 'instruction')
  assert.equal(response.shouldEndSession, false)
})

test('invalid signatures and stale timestamps do not reach the PC', async () => {
  const bad = {verify: async () => { throw Error('rejected') }}
  assert.equal((await call('IntentRequest', assert.fail, {}, bad)).status, 400)
  for (const timestamp of ['bad', new Date(0).toISOString(), new Date(Date.now()+300000).toISOString()])
    assert.equal((await call('IntentRequest', assert.fail, {timestamp})).status, 400)
  const wrong = {context:{System:{application:{applicationId:'other'}}}, request:{
    type:'LaunchRequest', requestId:'id', timestamp:new Date().toISOString()}}
  const result = await backupResponse(Buffer.from(JSON.stringify(wrong)),headers,pc,assert.fail,digest,signed)
  assert.equal(result.status, 400)
})

test('only an acknowledged signed delivery returns Sent', async () => {
  let received
  const send = async (url, body, h) => {
    received = {url, body, h}
    return {status:204}
  }
  const {response} = await (await call('IntentRequest', send)).json()
  assert.equal(received.url, pc.url + '/delivery')
  const expected = createHmac('sha256', Buffer.from(digest,'hex'))
    .update('MacroDeck Alexa delivery v1\n').update(received.body).digest('hex')
  assert.equal(received.h['x-macrodeck-signature'], expected)
  assert.equal(JSON.parse(received.body).text, 'my list')
  assert.equal(response.outputSpeech.text, 'Sent to your computer.')
  for (const fail of [async () => ({status:403}), async () => { throw Error('timeout') }]) {
    const failed = await (await call('IntentRequest', fail)).json()
    assert.match(failed.response.outputSpeech.text, /couldn't confirm/)
  }
})
