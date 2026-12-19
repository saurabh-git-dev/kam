import { createServer, request } from 'node:http'

const webhookPath = '/api/webhooks/github'
const webhookHeaders = ['content-type', 'content-length', 'x-github-delivery', 'x-github-event', 'x-hub-signature-256']

createServer((incoming, outgoing) => {
  if (incoming.method !== 'POST' || incoming.url !== webhookPath) {
    outgoing.writeHead(404).end()
    return
  }

  const headers = Object.fromEntries(webhookHeaders.flatMap(name => {
    const value = incoming.headers[name]
    return value === undefined ? [] : [[name, value]]
  }))
  const upstream = request('http://kam:8080' + webhookPath, { method: 'POST', headers }, response => {
    outgoing.writeHead(response.statusCode)
    response.on('error', error => outgoing.destroy(error))
    response.pipe(outgoing)
  })

  upstream.setTimeout(15000, () => upstream.destroy())
  upstream.on('error', () => {
    if (!outgoing.headersSent) outgoing.writeHead(502).end()
    else outgoing.destroy()
  })
  incoming.on('error', () => upstream.destroy())
  outgoing.on('close', () => {
    if (!outgoing.writableFinished) upstream.destroy()
  })
  incoming.pipe(upstream)
}).listen(8080, '0.0.0.0')
