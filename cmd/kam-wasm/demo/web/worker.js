// The demo's server: PGlite and kam's Go API, compiled to wasm, in one module Worker. The page passes it
// each /api request with a MessagePort to answer on.
import { PGlite } from "./pglite/index.js"
import { pg_trgm } from "./pglite/contrib/pg_trgm.js"
import "./wasm_exec.js"

const DEMO = { login: "admin@demo.test", password: "demo-password" }
const here = (path) => new URL(path, import.meta.url)
const started = performance.now()
const log = (...args) =>
    console.log(`[kam demo ${Math.round(performance.now() - started)} ms]`, ...args)

// What the demo keeps beside the database: the session cookie, since a Worker cannot use the page's cookies, and
// the build stamp of the migrations the database has.
const meta = (() => {
    const open = new Promise((resolve, reject) => {
        const request = indexedDB.open("kam-demo-meta", 1)
        request.onupgradeneeded = () => request.result.createObjectStore("meta")
        request.onsuccess = () => resolve(request.result)
        request.onerror = () => reject(request.error)
    })
    const run = (mode, act) =>
        open.then(
            (store) =>
                new Promise((resolve, reject) => {
                    const request = act(store.transaction("meta", mode).objectStore("meta"))
                    request.onsuccess = () => resolve(request.result)
                    request.onerror = () => reject(request.error)
                }),
        )
    return {
        get: (key) => run("readonly", (s) => s.get(key)),
        set: (key, value) => run("readwrite", (s) => s.put(value, key)),
    }
})()

let db
let jar = {}
const ready = (async () => {
    // One tab at a time: two PGlite copies over the same IndexedDB overwrite each other's files and break the
    // database for every later visit. The lock is held for as long as this worker lives.
    if (navigator.locks) {
        const held = await new Promise((resolve) =>
            navigator.locks.request("kam-demo", { ifAvailable: true }, (lock) => {
                resolve(Boolean(lock))
                return lock && new Promise(() => {})
            }),
        )
        if (!held)
            throw new Error(
                "the demo is already open in another tab of this browser; close it and reload",
            )
    }
    const [version, stamp, savedJar] = await Promise.all([
        fetch(here("version.json")).then((r) => r.json()),
        meta.get("stamp"),
        meta.get("jar"),
    ])
    jar = savedJar ?? {}
    // The first visit loads the database made at build time: migrated, seeded, two-step off.
    const fresh = !stamp
    const loadDataDir = fresh
        ? await fetch(here("kam-demo.tar.gz")).then((r) => r.blob())
        : undefined
    if (fresh)
        await new Promise((resolve) => {
            const request = indexedDB.deleteDatabase("/pglite/kam-demo")
            request.onsuccess = request.onerror = request.onblocked = resolve
        })
    db = await PGlite.create({ dataDir: "idb://kam-demo", loadDataDir, extensions: { pg_trgm } })
    log(fresh ? "PGlite ready, demo database loaded" : "PGlite ready")
    globalThis.kamPg = (message) =>
        db.runExclusive(() => db.execProtocolRaw(message, { syncToFs: false }))
    // An older copy runs only the migrations it lacks; a copy from this build runs none.
    globalThis.kamSkipMigrations = fresh || stamp === version.stamp
    const go = new Go()
    go.env = { GIN_MODE: "release" }
    const goReady = new Promise((resolve, reject) => {
        globalThis.kamReady = resolve
        globalThis.kamFailed = (message) => reject(new Error(message))
    })
    const { instance } = await WebAssembly.instantiateStreaming(
        fetch(here("kam.wasm")),
        go.importObject,
    )
    log("Go module loaded")
    go.run(instance)
    await goReady
    log(globalThis.kamSkipMigrations ? "API ready" : "migrations done, API ready")
    if (stamp !== version.stamp) {
        await db.syncToFs()
        await meta.set("stamp", version.stamp)
    }
    if (fresh) await call("POST", "/api/auth/login", DEMO)
    log("ready")
})()

// A browser follows kam's own redirects by itself, such as /api/me renewing an expired sign-in through
// /api/oauth/continue. Requests answered here never reach the browser's network, so the worker follows them.
async function serve(request) {
    let answer = await once(request)
    for (let hop = 0; hop < 5 && [301, 302, 303, 307, 308].includes(answer.status); hop++) {
        const to = answer.headers.find(([name]) => name.toLowerCase() === "location")?.[1]
        const next = to && new URL(to, location.origin)
        if (!next || next.origin !== location.origin || !next.pathname.startsWith("/api/")) break
        const same = answer.status === 307 || answer.status === 308
        request = {
            method: same ? request.method : "GET",
            url: next.pathname + next.search,
            headers: same
                ? request.headers
                : request.headers.filter(([name]) => !/^content-/i.test(name)),
            body: same ? request.body : null,
        }
        answer = await once(request)
    }
    return answer
}

async function once({ method, url, headers, body }) {
    const cookie = Object.entries(jar)
        .map(([name, value]) => `${name}=${value}`)
        .join("; ")
    // The Worker never sees the page's Origin header; every request here comes from this origin's own page.
    headers = headers.filter(([name]) => !["cookie", "origin"].includes(name.toLowerCase()))
    headers.push(["Origin", location.origin])
    if (cookie) headers.push(["Cookie", cookie])
    const answer = await globalThis.kamServe(
        method,
        url,
        headers,
        body ? new Uint8Array(body) : null,
    )
    let changed = false
    for (const [name, value] of answer.headers) {
        if (name.toLowerCase() !== "set-cookie") continue
        const [pair, ...attributes] = value.split(";")
        const at = pair.indexOf("=")
        const key = pair.slice(0, at).trim()
        const gone =
            attributes.some((a) => /^\s*max-age=(0|-)/i.test(a)) || pair.slice(at + 1).trim() === ""
        if (gone) delete jar[key]
        else jar[key] = pair.slice(at + 1).trim()
        changed = true
    }
    if (changed) await meta.set("jar", jar)
    // A change is saved to IndexedDB before it is answered, so a reload right after it keeps it.
    if (method !== "GET" && method !== "HEAD") await db.runExclusive(() => db.syncToFs())
    answer.headers = answer.headers.filter(([name]) => name.toLowerCase() !== "set-cookie")
    return answer
}

async function call(method, path, input) {
    const body = input === undefined ? null : new TextEncoder().encode(JSON.stringify(input))
    const answer = await serve({
        method,
        url: path,
        headers: [["Content-Type", "application/json"]],
        body,
    })
    if (answer.status >= 400) throw new Error(`${method} ${path}: ${answer.status}`)
}

self.onmessage = async ({ data: { request }, ports: [port] }) => {
    try {
        await ready
        const answer = await serve(request)
        port.postMessage(answer, [answer.body.buffer])
    } catch (error) {
        console.error(error)
        const body = new TextEncoder().encode(JSON.stringify({ title: String(error) }))
        port.postMessage({ status: 503, headers: [["Content-Type", "application/json"]], body }, [
            body.buffer,
        ])
    }
}
