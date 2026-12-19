import assert from 'node:assert/strict'
import { once } from 'node:events'
import { createServer } from 'node:http'
import test from 'node:test'
import { createCallbackBridge } from './slack-callback-bridge.mjs'

test('Slack callback bridge redirects a single workspace to loopback', async () => {
  const kam = 'http://127.0.0.1:5181'
  const path = '/api/v1/integrations/slack/account/callback'
  const state = 'x'.repeat(43)
  const server = createCallbackBridge(kam).listen(0, '127.0.0.1')
  try {
    await once(server, 'listening')
    const bridge = `http://127.0.0.1:${server.address().port}`
    const params = `?state=${state}&code=fake.slack-code&next=https://example.com`
    const response = await fetch(bridge + path + params, { redirect: 'manual' })
    assert.equal(response.status, 303)
    assert.equal(response.headers.get('location'), `${kam}${path}?state=${state}&code=fake.slack-code`)
    assert.equal(response.headers.get('referrer-policy'), 'no-referrer')
    assert.equal(response.headers.get('cache-control'), 'no-store')
    assert.equal((await fetch(bridge + path + params, { method: 'POST' })).status, 404)
    assert.equal((await fetch(bridge + path.replace('/v1/', '/v1/other/') + params)).status, 404)
    assert.equal((await fetch(bridge + path + params + '&code=duplicate')).status, 400)
    assert.equal((await fetch(bridge + '/settings/integrations')).status, 404)
    assert.equal((await fetch(bridge + '/api/webhooks/slack/commands', { method: 'POST' })).status, 404)
  } finally {
    await new Promise(resolve => server.close(resolve))
  }
})

test('Slack command relay forwards the original form and signature on its exact POST route', async t => {
  let received
  const upstream = createServer(async (request, response) => {
    const chunks = []
    for await (const chunk of request) chunks.push(chunk)
    received = { method: request.method, path: request.url, headers: request.headers, body: Buffer.concat(chunks) }
    response.writeHead(200, { 'Content-Type': 'application/json' }).end('{"response_type":"ephemeral"}')
  }).listen(0, '127.0.0.1')
  t.after(() => new Promise(resolve => upstream.close(resolve)))
  await once(upstream, 'listening')
  const server = createCallbackBridge('http://127.0.0.1:5181', `http://127.0.0.1:${upstream.address().port}`).listen(0, '127.0.0.1')
  t.after(() => new Promise(resolve => server.close(resolve)))
  await once(server, 'listening')
  const bridge = `http://127.0.0.1:${server.address().port}`
  const path = '/api/webhooks/slack/commands'
  const body = 'command=%2Fpilot&text=search+one%2Btwo'
  const response = await fetch(bridge + path, {
    method: 'POST',
    body,
    headers: {
      'Content-Type': 'application/x-www-form-urlencoded',
      'X-Slack-Request-Timestamp': '12345678',
      'X-Slack-Signature': 'v0=stub',
      Cookie: 'session=unrelated',
    },
  })
  assert.equal(response.status, 200)
  assert.deepEqual(await response.json(), { response_type: 'ephemeral' })
  assert.equal(received.method, 'POST')
  assert.equal(received.path, path)
  assert.deepEqual(received.body, Buffer.from(body))
  assert.equal(received.headers['content-type'], 'application/x-www-form-urlencoded')
  assert.equal(received.headers['x-slack-request-timestamp'], '12345678')
  assert.equal(received.headers['x-slack-signature'], 'v0=stub')
  assert.equal(received.headers.cookie, undefined)
  assert.equal((await fetch(bridge + path)).status, 404)
  assert.equal((await fetch(bridge + path + '?extra=1', { method: 'POST' })).status, 404)
  assert.equal((await fetch(bridge + path.replace('/slack/', '/slack/other/'), { method: 'POST' })).status, 404)
})
