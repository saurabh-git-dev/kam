// The demo's service worker (ATL-275): it answers the web app's /api requests through the page's Worker, which runs
// kam's API over PGlite. Live streams answer 204, which ends an EventSource; the demo has no live updates.
self.addEventListener("install", () => self.skipWaiting())
self.addEventListener("activate", (event) => event.waitUntil(self.clients.claim()))

self.addEventListener("fetch", (event) => {
    const url = new URL(event.request.url)
    if (url.origin !== location.origin) return
    if (url.pathname.startsWith("/api/")) {
        if (url.pathname.endsWith("/events")) event.respondWith(new Response(null, { status: 204 }))
        else event.respondWith(forward(event, url))
    } else if (event.request.mode === "navigate") {
        // A deep link that the static host does not know gets the web app.
        event.respondWith(fetch(event.request).then((r) => (r.ok ? r : fetch(self.registration.scope))))
    }
})

async function forward(event, url) {
    const client = await self.clients.get(event.clientId || event.resultingClientId)
    if (!client) return new Response("The demo page is not open.", { status: 503 })
    const request = event.request
    const body = ["GET", "HEAD"].includes(request.method) ? null : await request.arrayBuffer()
    const channel = new MessageChannel()
    const answer = new Promise((resolve) => (channel.port1.onmessage = (e) => resolve(e.data)))
    client.postMessage(
        { request: { method: request.method, url: url.pathname + url.search, headers: [...request.headers], body } },
        [channel.port2],
    )
    const { status, headers, body: out } = await answer
    const empty = status === 204 || status === 205 || status === 304 || request.method === "HEAD"
    return new Response(empty ? null : out, { status, headers })
}
