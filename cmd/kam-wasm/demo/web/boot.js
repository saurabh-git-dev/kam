// Starts the demo before the web app: a Worker runs kam's API over PGlite, and the page's fetch sends /api
// requests to it. build.sh replaces the app's own script tag with this one and names the app in data-app.
// A service worker (sw.js) also forwards /api requests that do not go through fetch, such as images, where the
// browser allows one; the demo works without it.
;(async () => {
    const script = document.currentScript
    const runtime = new URL(".", script.src)
    const base = new URL("..", runtime)
    // 404.html sends a deep link here as ?to=; put the address back before the app reads it.
    const to = new URLSearchParams(location.search).get("to")
    if (to) history.replaceState(null, "", new URL(to.replace(/^\//, ""), base))
    const worker = new Worker(new URL("worker.js", runtime), { type: "module" })
    const ask = (request) => {
        const channel = new MessageChannel()
        const answer = new Promise((resolve) => (channel.port1.onmessage = (e) => resolve(e.data)))
        worker.postMessage({ request }, [channel.port2])
        return answer
    }
    // The session's cookies stay in the worker, so the page always asks it who is signed in.
    document.cookie = "kam_signed_in=1; path=/"
    // How long each API call took, from the page; read window.kamDemoTimes in the console.
    window.kamDemoTimes = []
    const pageFetch = window.fetch.bind(window)
    window.fetch = async (input, init) => {
        const request = new Request(input, init)
        const url = new URL(request.url)
        if (url.origin !== location.origin || !url.pathname.startsWith("/api/"))
            return pageFetch(input, init)
        // Live streams are not in the demo; a 204 ends an EventSource for good.
        if (url.pathname.endsWith("/events")) return new Response(null, { status: 204 })
        const body = ["GET", "HEAD"].includes(request.method) ? null : await request.arrayBuffer()
        const asked = performance.now()
        const answer = await ask({
            method: request.method,
            url: url.pathname + url.search,
            headers: [...request.headers],
            body,
        })
        const { status, headers, body: data } = answer
        // The worker answers 503 when the demo could not start; the app only says it is unavailable, so say why.
        if (status === 503) problem(reason(data))
        window.kamDemoTimes.push([
            request.method,
            url.pathname,
            status,
            Math.round(asked),
            Math.round(performance.now() - asked),
        ])
        const empty = [204, 205, 304].includes(status) || request.method === "HEAD"
        return new Response(empty ? null : data, { status, headers })
    }
    // EventSource does not use fetch; the demo has no live updates, so it never opens.
    window.EventSource = class extends EventTarget {
        static CLOSED = 2
        readyState = 2
        close() {}
    }
    const sw = navigator.serviceWorker
    if (sw) {
        sw.addEventListener("message", (event) => worker.postMessage(event.data, event.ports))
        sw.startMessages()
        sw.register(new URL("sw.js", base), { scope: base.pathname }).catch((error) =>
            console.warn("kam demo: no service worker", error),
        )
    }
    // Reset loads the shipped database again: it drops this browser's copy and the saved session.
    const reset = async () => {
        if (!confirm("Reset the demo? Your changes in this browser are lost.")) return
        worker.terminate()
        const gone = (name) =>
            new Promise((resolve) => {
                const request = indexedDB.deleteDatabase(name)
                request.onsuccess = request.onerror = request.onblocked = resolve
            })
        await Promise.all(["/pglite/kam-demo", "kam-demo-meta"].map(gone))
        location.assign(base)
    }
    const note = document.createElement("div")
    note.innerHTML =
        "kam demo: runs in this browser only. Sign in as admin@demo.test with demo-password. <button type=button>Reset demo</button>"
    note.style.cssText =
        "position:fixed;right:8px;bottom:8px;z-index:99999;padding:4px 10px;border-radius:6px;font:12px system-ui;background:#4338ca;color:#fff;opacity:.9"
    note.querySelector("button").style.cssText =
        "margin-left:6px;text-decoration:underline;color:inherit;font:inherit"
    note.querySelector("button").onclick = reset
    function reason(data) {
        try {
            return JSON.parse(new TextDecoder().decode(data)).title
        } catch {
            return "unknown error"
        }
    }
    // A worker that dies, for example out of memory on a phone, answers nothing again.
    worker.onerror = (event) => problem(event.message || "the demo's worker stopped")
    function problem(why) {
        console.error("kam demo could not start:", why)
        note.firstChild.textContent = `kam demo could not start: ${why}. `
        note.style.background = "#b91c1c"
    }
    const demo = { login: "admin@demo.test", password: "demo-password" }
    new MutationObserver(() => {
        for (const form of document.querySelectorAll(
            'form:has(input[name="login"]):not([data-demo])',
        )) {
            form.dataset.demo = ""
            for (const [name, value] of Object.entries(demo)) {
                const input = form.querySelector(`input[name="${name}"]`)
                if (input && !input.value) input.value = value
            }
        }
    }).observe(document.documentElement, { childList: true, subtree: true })
    if (document.body) document.body.append(note)
    else addEventListener("DOMContentLoaded", () => document.body.append(note))
    await import(new URL(script.dataset.app, location.href))
})()
