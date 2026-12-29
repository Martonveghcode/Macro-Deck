import { createHmac } from 'node:crypto'
import { isUtf8 } from 'node:buffer'
import { SkillRequestSignatureVerifier } from 'ask-sdk-express-adapter'

const verifier = new SkillRequestSignatureVerifier()
const context = 'MacroDeck Alexa delivery v1\n'
const allowedCertificate = /^https:\/\/s3\.amazonaws\.com(?::443)?\/echo\.api\/[a-zA-Z0-9._/-]+$/

function answer(text, ask = false) {
  const response = {shouldEndSession: !ask}
  if (text) response.outputSpeech = {type: 'PlainText', text}
  if (ask) response.directives = [{
    type: 'Dialog.ElicitSlot', slotToElicit: 'instruction',
    updatedIntent: {name: 'PromptIntent', confirmationStatus: 'NONE',
      slots: {instruction: {name: 'instruction', confirmationStatus: 'NONE'}}}
  }]
  return Response.json({version: '1.0', response}, {headers: {'cache-control': 'no-store'}})
}

// Verify the exact Amazon envelope before answering or signing a shorter
// delivery. Only the instruction needs to cross the slow backup connection.
export async function backupResponse(body, headers, pc, forward, digest, check = verifier) {
  const invalid = () => new Response(null, {status: 400})
  const cert = headers.signaturecertchainurl
  if (!isUtf8(body) || !allowedCertificate.test(cert) || cert.includes('..')) return invalid()
  let request
  try {
    const raw = body.toString('utf8')
    const data = JSON.parse(raw)
    request = data.request
    const stamp = Date.parse(request.timestamp)
    if (!Number.isFinite(stamp) || Math.abs(Date.now() - stamp) > 150000 ||
        typeof request.requestId !== 'string' || !request.requestId || request.requestId.length > 512 ||
        !pc.skill || data.context?.System?.application?.applicationId !== pc.skill ||
        (data.session && data.session.application?.applicationId !== pc.skill)) return invalid()
    await check.verify(raw, headers)
  } catch { return invalid() }

  const ask = () => answer('What should I send to your computer?', true)
  if (request.type === 'LaunchRequest') return ask()
  if (request.type === 'SessionEndedRequest') return answer()
  if (request.type !== 'IntentRequest') return invalid()
  const intent = request.intent?.name
  if (['AMAZON.StopIntent','AMAZON.CancelIntent','AMAZON.NavigateHomeIntent'].includes(intent))
    return answer('Okay.')
  if (intent !== 'PromptIntent' && !/^Forward[A-Z][a-z]+Intent$/.test(intent)) return ask()
  const text = request.intent.slots?.instruction?.value?.trim()
  if (!text || text === '?' || Buffer.byteLength(text) > 8192) return ask()

  const packet = Buffer.from(JSON.stringify({
    skill: pc.skill, id: request.requestId, at: request.timestamp, intent, text
  }))
  if (!/^[\da-f]{64}$/.test(digest)) throw new Error('Missing relay credential')
  const mac = createHmac('sha256', Buffer.from(digest, 'hex')).update(context).update(packet).digest('hex')
  try {
    const result = await forward(pc.url + '/delivery', packet, {
      'content-type': 'application/json', 'x-macrodeck-signature': mac
    }, 5300)
    if (result.status === 204) return answer('Sent to your computer.')
    console.warn('Backup delivery rejected', result.status)
  } catch { console.warn('Backup delivery unavailable') }
  return answer("I couldn't confirm delivery. Check the Macro Deck inbox.")
}
