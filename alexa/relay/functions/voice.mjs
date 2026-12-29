import { createHash } from 'node:crypto'
import { request } from 'node:https'
import { lookup } from 'node:dns'
import { isIPv4 } from 'node:net'
import { gzipSync } from 'node:zlib'
import { getStore } from '@netlify/blobs'
import { backupResponse } from '../backup.mjs'

export const config = { path: '/alexa' }
const tunnel = /^https:\/\/[a-z0-9-]{8,63}\.(?:trycloudflare\.com|(?:app\.)?lhr\.life)$/
const empty = status => new Response(null, {status, headers: {'cache-control': 'no-store'}})

// Newly assigned tunnel names sometimes have a cached negative answer in
// the regional resolver. Ask Cloudflare directly on that specific failure.
// The original hostname is still used for SNI and certificate verification.
function resolveTunnel(host, options, done) {
  lookup(host, {family:4}, async (error, ip) => {
    if (error?.code !== 'ENOTFOUND') return done(error, ip, 4)
    try {
      const dns = await fetch('https://cloudflare-dns.com/dns-query?type=A&name=' + host, {
        headers:{accept:'application/dns-json'}, signal:AbortSignal.timeout(1500)
      })
      const data = await dns.json()
      const address = data.Answer?.find(a => a.type === 1 && isIPv4(a.data))?.data
      if (address) return done(null, address, 4)
    } catch { /* use the original lookup error */ }
    done(error)
  })
}

function forward(url, body, headers, timeout = 6700) {
  return new Promise((resolve, reject) => {
    const req = request(url, {
      family:4, lookup:resolveTunnel, method:body ? 'POST' : 'GET', headers,
      signal:AbortSignal.timeout(timeout)
    }, res => {
      const chunks = []
      res.on('data', chunk => chunks.push(chunk))
      res.on('end', () => resolve({status:res.statusCode, data:Buffer.concat(chunks)}))
      res.on('error', reject)
    })
    req.on('error', reject)
    req.end(body)
  })
}

// Blobs contains registration metadata only. Older receivers don't advertise
// compact delivery, so keep sending them the original signed request.
export default async function voice(req) {
  const store = getStore({name: 'voice', consistency: 'strong'})
  if (req.method === 'PUT') {
    const auth = req.headers.get('authorization') || ''
    if (!auth.startsWith('Bearer ') ||
        createHash('sha256').update(auth.slice(7)).digest('hex') !== process.env.REGISTRATION_SHA256)
      return empty(403)
    const url = await req.text()
    if (!tunnel.test(url)) return empty(400)
    const skill = req.headers.get('x-macrodeck-compact-skill')
    if (skill && !/^amzn1\.ask\.skill\.[a-f0-9-]{36}$/i.test(skill)) return empty(400)
    // Only register a live origin serving the isolated Alexa receiver.
    try {
      const probe = await forward(url + '/ready')
      if (probe.status !== 204) return empty(502)
      await store.setJSON('pc', {url, skill, expires: Date.now() + 3600000})
      return empty(204)
    } catch { return empty(503) }
  }
  if (req.method !== 'POST') return empty(405)
  const signature = req.headers.get('signature-256')
  const cert = req.headers.get('signaturecertchainurl')
  if (!signature || !cert) return empty(400)
  const body = Buffer.from(await req.arrayBuffer())
  if (body.byteLength > 262144) return empty(413)
  const pc = await store.get('pc', {type: 'json'})
  if (!pc || !tunnel.test(pc.url) || pc.expires <= Date.now()) return empty(503)
  try {
    const headers = {'content-type':'application/json', 'signature-256':signature, signaturecertchainurl:cert}
    if (pc.skill && pc.url.endsWith('.lhr.life'))
      return await backupResponse(body, headers, pc, forward, process.env.REGISTRATION_SHA256)
    // The free backup is bandwidth limited. Keep Amazon's exact signed
    // bytes while reducing the size of the repeated context and session.
    const compress = pc.url.endsWith('.lhr.life') && body.length > 512
    if (compress) headers['content-encoding'] = 'gzip'
    const res = await forward(pc.url + '/alexa', compress ? gzipSync(body) : body, headers)
    if (res.status !== 200) return empty(res.status === 400 ? 400 : 503)
    return new Response(res.data, {headers:{'content-type':'application/json','cache-control':'no-store'}})
  } catch { return empty(503) }
}
