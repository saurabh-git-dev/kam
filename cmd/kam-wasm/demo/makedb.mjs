// Makes the demo's ready database: kam's slim API, built natively, runs its migrations against PGlite in
// Node through pglite-socket, the demo is seeded through the API, and the data folder is saved for the browser to load.
// Usage: node makedb.mjs <kam-binary> <out.tar.gz>
import { spawn } from "node:child_process"
import { writeFile } from "node:fs/promises"
import { gzipSync } from "node:zlib"
import { PGlite } from "@electric-sql/pglite"
import { pg_trgm } from "@electric-sql/pglite/contrib/pg_trgm"
import { PGLiteSocketServer } from "@electric-sql/pglite-socket"

const [binary, out] = process.argv.slice(2)
const DEMO = { name: "Demo Admin", email: "admin@demo.test", password: "demo-password" }
const port = 55441, apiPort = 18291, origin = `http://127.0.0.1:${apiPort}`

const db = await PGlite.create({ extensions: { pg_trgm } })
const socket = new PGLiteSocketServer({ db, port, host: "127.0.0.1" })
await socket.start()
const kam = spawn(binary, [], {
    stdio: ["ignore", "ignore", "inherit"],
    env: {
        ...process.env,
        GIN_MODE: "release",
        KAM_ADDR: `127.0.0.1:${apiPort}`,
        KAM_ORIGIN: origin,
        DATABASE_URL: `postgres://postgres@127.0.0.1:${port}/postgres?sslmode=disable&pool_max_conns=1&default_query_exec_mode=describe_exec`,
    },
})
const jar = {}
const call = async (method, path, input) => {
    const response = await fetch(origin + path, {
        method,
        headers: { "Content-Type": "application/json", Origin: origin, Cookie: Object.entries(jar).map(([k, v]) => `${k}=${v}`).join("; ") },
        body: input === undefined ? undefined : JSON.stringify(input),
    })
    for (const value of response.headers.getSetCookie()) {
        const [name, ...rest] = value.split(";")[0].split("=")
        jar[name] = rest.join("=")
    }
    const text = await response.text()
    if (!response.ok) throw new Error(`${method} ${path}: ${response.status} ${text}`)
    return text ? JSON.parse(text) : null
}
for (let i = 0; ; i++) {
    try {
        await call("GET", "/api/auth/options")
        break
    } catch (error) {
        if (i > 600) throw error
        await new Promise((r) => setTimeout(r, 100))
    }
}

// A root account with two-step off, a project with a few items, a comment and a wiki page. No real names.
// This API never opens the setup by itself, as the server does when it starts.
await db.exec(
    "UPDATE instance_settings SET root_two_step=false, two_step_required=false, setup_open_until=now()+interval '1 hour'",
)
await call("POST", "/api/auth/setup", DEMO)
await db.exec("UPDATE instance_settings SET onboarding='done'")
await call("POST", "/api/v1/projects", { key: "DEMO", name: "Demo project" })
const states = (
    await db.query(
        "SELECT s.id, s.state_group FROM project_states s JOIN projects p ON p.id=s.project_id WHERE p.key='DEMO' ORDER BY s.position",
    )
).rows
const state = (group) => (states.find((s) => s.state_group === group) ?? states[0]).id
const items = [
    ["Sketch the onboarding flow", "started", "high"],
    ["Write the first-week checklist", "unstarted", "medium"],
    ["Pick a name for the team space", "unstarted", "low"],
    ["Set up the weekly review", "backlog", "none"],
    ["Share the plan with the team", "completed", "medium"],
]
const added = []
for (const [title, group, priority] of items)
    added.push(await call("POST", "/api/v1/projects/DEMO/items", { title, stateId: state(group), priority }))
await call("POST", `/api/v1/projects/DEMO/items/${added[0].id}/comments`, { body: "First draft is in the wiki. Comments welcome." })
await call("POST", "/api/v1/wiki", {
    title: "Onboarding plan",
    body: "What a new teammate does in the first week.\n\n- Day 1: accounts and tools\n- Day 2: meet the team\n- Day 3: first small task\n",
})

kam.kill()
await socket.stop()
// kam never creates a database, so the two template databases (a third of the folder) are not shipped.
await db.exec("UPDATE pg_database SET datistemplate=false WHERE datname IN ('template0','template1')")
for (const sql of ["DROP DATABASE template0", "DROP DATABASE template1", "VACUUM FULL", "CHECKPOINT"]) await db.exec(sql)
const wal = (
    await db.query(
        "SELECT w.file_name AS current, w.file_offset AS at, c.redo_wal_file AS redo, r.file_offset AS redo_at FROM pg_walfile_name_offset(pg_current_wal_lsn()) w, pg_control_checkpoint() c, pg_walfile_name_offset(c.redo_lsn) r",
    )
).rows[0]
const tar = new Uint8Array(await (await db.dumpDataDir("none", false)).arrayBuffer())
await db.close()
// Most of the folder is two 16 MB WAL segments. Only the ones from the last checkpoint on are needed, and the
// current one only up to where it was written; zeros after that read as the end of the WAL and pack to nothing.
const text = (at, size) => new TextDecoder().decode(tar.subarray(at, at + size)).replace(/\0.*$/s, "")
const kept = []
for (let at = 0; at + 512 <= tar.length && tar[at]; ) {
    const name = text(at, 100), size = parseInt(text(at + 124, 12).trim() || "0", 8)
    const end = at + 512 + Math.ceil(size / 512) * 512
    const segment = name.match(/pg_wal\/([0-9A-F]{24})$/)?.[1]
    if (segment && (segment < wal.redo || segment > wal.current)) {
        at = end
        continue
    }
    if (segment === wal.current) tar.fill(0, at + 512 + Number(wal.at), at + 512 + size)
    // Recovery starts reading at the checkpoint; whole pages before it, after the segment's first page, are unused.
    if (segment === wal.redo) tar.fill(0, at + 512 + 8192, at + 512 + Math.floor(Number(wal.redo_at) / 8192) * 8192)
    kept.push(tar.subarray(at, end))
    at = end
}
kept.push(new Uint8Array(1024))
const packed = gzipSync(Buffer.concat(kept), { level: 9 })
await writeFile(out, packed)
console.log(`made ${out}: ${packed.length} bytes, WAL ${wal.redo}..${wal.current}+${wal.at}`)
