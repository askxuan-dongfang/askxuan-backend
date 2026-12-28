// Local test only. No arbitrary proxy targets, raw documents or authentication material in logs.
import {createServer, request} from 'node:http'
import {randomUUID} from 'node:crypto'
import {readFile, rename, writeFile, unlink, access} from 'node:fs/promises'
import {setTimeout as sleep} from 'node:timers/promises'

const routes = [
  /^\/health$/,
  /^\/api\/v1\/system\/(?:info|version)$/,
  /^\/api\/v1\/knowledge-bases(?:\/[a-zA-Z0-9_-]+(?:\/(?:hybrid-search|knowledge(?:\/(?:manual|file))?))?)?$/,
  /^\/api\/v1\/(?:knowledge\/[a-zA-Z0-9_-]+(?:\/reparse)?|chunks\/(?:by-id\/)?[a-zA-Z0-9_-]+|initialization\/config\/[a-zA-Z0-9_-]+)$/,
  /^\/api\/v1\/models(?:\/[a-zA-Z0-9_.-]+(?:\/(?:debug|credentials))?)?$/,
  /^\/api\/v1\/knowledgebase\/[a-zA-Z0-9_-]+\/wiki\/[a-zA-Z0-9_/-]*$/,
]

createServer(async (req, res) => {
  const path = req.url.split('?')[0]
  if (!routes.some(route => route.test(path))) {
    const boot = /^\/api\/v1\/(?:auth\/(?:register|login)|tenants\/\d+\/api-keys)$/.test(path)
    const allowed = await access('/spool/bootstrap').then(() => true, () => false)
    if (!boot || !allowed || req.headers['x-lab-boot'] !== process.env.LOCAL_BOOT) {
      res.writeHead(404).end()
      return
    }
  }
  const headers = {...req.headers, host: 'knowledge:18086'}
  delete headers['x-lab-boot']
  const proxy = request({hostname: 'knowledge', port: 18086, path: req.url, headers, method: req.method}, response => {
    res.writeHead(response.statusCode, response.headers)
    response.pipe(res)
  })
  proxy.on('error', () => res.writeHead(502).end())
  req.pipe(proxy)
}).listen(8080, '0.0.0.0')

createServer(async (req, res) => {
  if (req.method !== 'POST' || req.url !== '/v1/embeddings' ||
      req.headers.authorization !== 'Bearer ' + process.env.LOCAL_EMBEDDING) {
    res.writeHead(404).end()
    return
  }
  const file = '/spool/' + randomUUID()
  try {
    let payload = ''
    req.setEncoding('utf8')
    for await (const chunk of req) {
      payload += chunk
      if (payload.length > 1000000) throw Error()
    }
    const {input} = JSON.parse(payload)
    const rows = Array.isArray(input) ? input : [input]
    if (!rows.length || rows.length > 128 || !rows.every(s => typeof s === 'string' && s.trim())) throw Error()
    await writeFile(file + '.tmp', JSON.stringify(rows))
    await rename(file + '.tmp', file + '.request')
    for (let step = 0; step < 200; ++step) {
      const raw = await readFile(file + '.response', 'utf8').catch(() => null)
      if (raw) {
        let vectors
        try { vectors = JSON.parse(raw) } catch { await sleep(50); continue }
        if (vectors.length !== rows.length || !vectors.every(row => row.length === Number(process.env.DIMENSION))) throw Error()
        const data = vectors.map((embedding, index) => ({object: 'embedding', index, embedding}))
        const count = rows.join('').length
        res.writeHead(200, {'content-type': 'application/json'})
        res.end(JSON.stringify({object: 'list', model: 'apple-chinese-local', data, usage: {prompt_tokens: count, total_tokens: count}}))
        return
      }
      await sleep(50)
    }
    throw Error()
  } catch {
    res.writeHead(400).end()
  } finally {
    for (const suffix of ['.request','.response','.tmp']) await unlink(file + suffix).catch(() => {})
  }
}).listen(9981, '0.0.0.0')
