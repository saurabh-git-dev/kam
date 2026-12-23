import type { APIRequestContext, Page } from "@playwright/test"
import { deflateSync } from "node:zlib"
import { expect, kam } from "../fixtures"

const long = "A longer comment that explains what was tried and what came of it. "
const diagram =
    "```mermaid\nflowchart TD\n  A[Open] --> B{Unread?}\n  B -->|Yes| C[First unread]\n  B -->|No| D[Newest]\n```"

export const tall = (long.repeat(14) + "\n\n").repeat(4)
export const withPicture = () => `With a picture.\n\n![one](file:${crypto.randomUUID()})`

/** Short and long comments, some with a picture or a diagram: what makes a list change size while it is drawn. */
function bodyOf(i: number) {
    if (i % 9 === 4) return withPicture()
    if (i % 11 === 6) return diagram
    return `Comment ${i}. ` + (i % 4 === 1 ? long.repeat(14) : "")
}

function pngPart(name: string, data: Buffer) {
    const out = Buffer.alloc(12 + data.length)
    out.writeUInt32BE(data.length)
    out.write(name, 4, "latin1")
    data.copy(out, 8)
    let crc = ~0
    for (const byte of out.subarray(4, 8 + data.length)) {
        crc ^= byte
        for (let bit = 0; bit < 8; bit++) crc = (crc >>> 1) ^ (crc & 1 ? 0xedb88320 : 0)
    }
    out.writeUInt32BE(~crc >>> 0, 8 + data.length)
    return out
}

function picture(width: number, height: number) {
    const head = Buffer.from([0, 0, 0, 0, 0, 0, 0, 0, 8, 0, 0, 0, 0])
    head.writeUInt32BE(width, 0)
    head.writeUInt32BE(height, 4)
    return Buffer.concat([
        Buffer.from("89504e470d0a1a0a", "hex"),
        pngPart("IHDR", head),
        pngPart("IDAT", deflateSync(Buffer.alloc((width + 1) * height, 200))),
        pngPart("IEND", Buffer.alloc(0)),
    ])
}

const wait = (ms: number) => new Promise((done) => setTimeout(done, ms))

/** The test kam stores no files, so the browser is handed the pictures, a little late as over a network. */
export async function givePictures(page: Page) {
    const image = picture(900, 700)
    await page.route(/\/api\/v1\/files[?/]/, async (route) => {
        await wait(400)
        const ids = new URL(route.request().url()).searchParams.getAll("id")
        const items = ids.map((id) => ({
            id,
            fileName: "one.png",
            mediaType: "image/png",
            sizeBytes: image.length,
            createdAt: new Date().toISOString(),
        }))
        await route.fulfill(
            ids.length ? { json: { items } } : { body: image, contentType: "image/png" },
        )
    })
}

export async function slowComments(page: Page, ms: number) {
    await page.route(/\/comments(\?|$)/, async (route) => {
        if (route.request().method() === "GET") await wait(ms)
        await route.continue()
    })
}

export type Thread = { key: string; title: string; ids: number[]; post: Post }
type Post = (body: string, replyTo?: number) => Promise<number>

/**
 * An item with a long discussion by the admin, in a project of its own. The member is assigned before the last
 * `unread` comments, so those are unread for them.
 */
export async function longThread(
    admin: APIRequestContext,
    member: APIRequestContext,
    { count = 60, unread = 0, firstUnread = "" } = {},
): Promise<Thread> {
    const headers = { Origin: kam.url }
    const send = async (path: string, data: object) => {
        const answer = await admin.post("/api/v1/projects" + path, { data, headers })
        expect(answer.ok(), `${path}: ${answer.status()}`).toBe(true)
        return answer
    }
    const letters = Array.from({ length: 5 }, () => String.fromCharCode(65 + Math.random() * 26))
    const project = "S" + letters.join("")
    await send("", { key: project, name: "Scroll " + project })
    await send(`/${project}/members`, { email: kam.people.member, role: "member" })
    const board = await (await member.get(`/api/v1/projects/${project}/board`)).json()
    const title = "Long discussion"
    const item = await (
        await send(`/${project}/items`, { title, stateId: board.states[0].id })
    ).json()
    const path = `/${project}/items/${item.id}`
    const newest = async () => {
        const answer = await member.get(`/api/v1/projects${path}/comments`)
        const { comments } = (await answer.json()) as { comments: { id: number }[] }
        return Math.max(...comments.map((one) => one.id))
    }
    const post: Post = async (body, replyTo) => {
        await send(path + "/comments", { body, replyTo })
        return newest()
    }
    const people = board.people as { id: string; name: string }[]
    const personId = people.find((one) => one.name === "Max Member")!.id
    const assign = () => send(path + "/assignees", { personId, selected: true })
    const ids: number[] = []
    for (let i = 1; i <= count; i++) {
        const first = i === count - unread + 1
        if (first) await assign()
        ids.push(await post(first ? firstUnread || `Comment ${i}.` : bodyOf(i)))
    }
    if (!unread) await assign()
    await expect
        .poll(
            async () => {
                const answer = await member.get(`/api/v1/projects/${project}/changes`)
                const { changes } = (await answer.json()) as { changes: { field: string }[] | null }
                return changes?.filter((one) => one.field === "comment").length ?? 0
            },
            { timeout: 30_000 },
        )
        .toBe(unread)
    return { key: project + "-1", title, ids, post }
}
