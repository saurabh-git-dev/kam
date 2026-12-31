import { afterEach, expect, it, vi } from "vitest"
import { mayPass } from "../lib/request"
import { uploadDraft } from "./uploadFile"

const file = new File(["x"], "shot.png")
const answer = (status: number, detail: string) =>
    vi.stubGlobal(
        "fetch",
        vi.fn(async () => Response.json({ detail }, { status })),
    )
const failure = () => uploadDraft(file).catch((problem: Error) => problem)

afterEach(() => vi.unstubAllGlobals())

it("names the file and gives kam's reason when an upload is refused", async () => {
    answer(403, "You cannot add files here.")
    const problem = await failure()
    expect(problem).toHaveProperty(
        "message",
        "Could not upload shot.png. You cannot add files here.",
    )
    expect(mayPass(problem)).toBe(false)
})

it("tells a busy server and a lost connection from a refusal", async () => {
    answer(503, "Busy.")
    expect(mayPass(await failure())).toBe(true)
    vi.stubGlobal("fetch", vi.fn().mockRejectedValue(new TypeError("Failed to fetch")))
    const lost = await failure()
    expect(mayPass(lost)).toBe(true)
    expect(lost).toHaveProperty("message", expect.stringContaining("cannot be reached"))
})
