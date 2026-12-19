import { createServer, request as sendRequest } from 'node:http'
import { pipeline } from 'node:stream'
import { pathToFileURL } from 'node:url'

function relayCommand(request, response, upstreamURL) {
  const headers = {}
  for (const name of ['content-type', 'content-length', 'x-slack-request-timestamp', 'x-slack-signature']) {
    if (request.headers[name] !== undefined) headers[name] = request.headers[name]
  }
  const upstream = sendRequest(upstreamURL, { method: 'POST', headers }, result => {
    if (result.headers['content-type']) response.setHeader('Content-Type', result.headers['content-type'])
    response.writeHead(result.statusCode)
    pipeline(result, response, () => {})
  })
  const timeout = setTimeout(() => upstream.destroy(new Error('kam command timed out')), 2500)
  response.on('close', () => {
    clearTimeout(timeout)
    upstream.destroy()
  })
  upstream.on('error', () => {
    if (!response.headersSent) response.writeHead(502).end()
    else response.destroy()
  })
  request.on('error', () => upstream.destroy())
  request.pipe(upstream)
}

export function createCallbackBridge(localOrigin, commandOrigin, interactive = false) {
  const local = new URL(localOrigin)
  if (!['http:', 'https:'].includes(local.protocol) || !['127.0.0.1', 'localhost', '[::1]'].includes(local.hostname) ||
      local.pathname !== '/' || local.username || local.password || local.search || local.hash) {
    throw new Error('Slack callback bridge requires an kam loopback origin')
  }
  const callbackPath = '/api/v1/integrations/slack/account/callback'
  const webhook = '/api/webhooks/slack'
  const commandPaths = new Set([`${webhook}/commands`])
  if (interactive) {
    commandPaths.add(`${webhook}/interactions`)
    commandPaths.add(`${webhook}/events`)
  }
  return createServer((request, response) => {
    response.setHeader('Cache-Control', 'no-store')
    response.setHeader('Referrer-Policy', 'no-referrer')
    if (commandOrigin && request.method === 'POST' && commandPaths.has(request.url)) {
      relayCommand(request, response, new URL(request.url, commandOrigin))
      return
    }
    const queryStart = request.url.indexOf('?')
    const path = queryStart < 0 ? request.url : request.url.slice(0, queryStart)
    const query = queryStart < 0 ? '' : request.url.slice(queryStart + 1)
    if (request.method !== 'GET' || path !== callbackPath) {
      response.writeHead(404).end()
      return
    }
    const params = new URLSearchParams(query)
    const states = params.getAll('state')
    const codes = params.getAll('code')
    const errors = params.getAll('error')
    if (states.length !== 1 || !/^[A-Za-z0-9_-]{32,128}$/.test(states[0]) || codes.length + errors.length !== 1 ||
        (codes.length === 1 && !/^[A-Za-z0-9._~-]{1,1024}$/.test(codes[0])) ||
        (errors.length === 1 && !/^[a-z_]{1,64}$/.test(errors[0]))) {
      response.writeHead(400).end()
      return
    }
    const destination = new URL(callbackPath, local.origin)
    destination.searchParams.set('state', states[0])
    if (codes.length) destination.searchParams.set('code', codes[0])
    else destination.searchParams.set('error', errors[0])
    response.writeHead(303, { Location: destination.href }).end()
  })
}

if (pathToFileURL(process.argv[1] ?? '').href === import.meta.url) {
  const commandOrigin = process.env.KAM_SLACK_COMMAND_RELAY_ENABLED === 'true' ? 'http://kam:8080' : undefined
  const interactive = process.env.KAM_SLACK_INTERACTION_RELAY_ENABLED === 'true'
  createCallbackBridge(process.env.KAM_SLACK_CALLBACK_LOCAL_ORIGIN, commandOrigin, interactive).listen(8080, '0.0.0.0')
}
