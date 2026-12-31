import { describe, expect, it, vi } from "vitest"
import { Refused, unreachable } from "../lib/request"

const check = vi.fn()
const asked = vi.fn()
vi.mock("../api/hooks/wiki", () => ({ checkTextFiles: (...args: unknown[]) => check(...args) }))
vi.mock("../lib/confirm", () => ({ confirm: (...args: unknown[]) => asked(...args) }))

const { fileNameIn, mayHandOver, saveWithFiles } = await import("./unavailableFiles")
const a = "11111111-1111-4111-8111-111111111111"
const b = "22222222-2222-4222-8222-222222222222"

describe("files that won't show", () => {
    it("names a file by its alt text, or as an image", () => {
        expect(fileNameIn(`![screenshot.png](file:${a}) ![](file:${b})`, a)).toBe("screenshot.png")
        expect(fileNameIn(`![](file:${b})`, b)).toBe("an image")
    })

    it("saves at once when every file can be added", async () => {
        expect(await saveWithFiles("no files", { item: "x" })).toBe(true)
        check.mockResolvedValueOnce({ files: [{ id: a, use: "attach" }] })
        expect(await saveWithFiles(`![a](file:${a})`, { item: "x" })).toBe(true)
        expect(asked).not.toHaveBeenCalled()
    })

    it("asks first, going back by default", async () => {
        check.mockResolvedValue({
            files: [
                { id: a, use: "unavailable" },
                { id: b, use: "unavailable" },
            ],
        })
        const text = `![one.png](file:${a}) ![](file:${b})`
        asked.mockImplementationOnce((question) => question.stay())
        expect(await saveWithFiles(text, { item: "x" })).toBe(false)
        const question = asked.mock.calls[0][0]
        expect(question).toMatchObject({
            title: "Some files won’t show here",
            cancel: "Go back and edit",
            action: "Save anyway",
            list: ["one.png", "an image"],
        })
        asked.mockImplementationOnce((_question, go) => go())
        expect(await saveWithFiles(text, { item: "x" })).toBe(true)
    })

    it("says one file in the singular", async () => {
        check.mockResolvedValue({
            files: [
                { id: a, use: "unavailable" },
                { id: b, use: "keep" },
            ],
        })
        asked.mockImplementationOnce((_question, go) => go())
        expect(await saveWithFiles(`![shot.png](file:${a}) ![b](file:${b})`, { page: "p" })).toBe(
            true,
        )
        const question = asked.mock.calls.at(-1)![0]
        expect(question.title).toBe("One file won’t show here")
        expect(question.list).toEqual(["shot.png"])
        expect(question.about).toContain("An image in this text can’t be added here.")
        expect(check).toHaveBeenLastCalledWith(expect.any(String), { page: "p" })
    })
})

describe("files of a text that is sent later", () => {
    const text = `![a](file:${a}) ![b](file:${b})`

    it("asks nothing about files pasted here", async () => {
        check.mockClear()
        expect(await mayHandOver(text, { item: "x" }, 2)).toBe(true)
        expect(check).not.toHaveBeenCalled()
    })

    it("goes on without a connection, but not when kam refuses to look", async () => {
        check.mockRejectedValueOnce(unreachable())
        expect(await mayHandOver(text, { item: "x" }, 1)).toBe(true)
        check.mockRejectedValueOnce(new Refused(403, "No."))
        await expect(mayHandOver(text, { item: "x" }, 1)).rejects.toThrow("No.")
    })
})
