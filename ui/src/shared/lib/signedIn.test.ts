import { afterEach, describe, expect, it, vi } from "vitest"
import { Refused } from "./request"
import { whenSignedIn } from "./signedIn"

const mark = (value: string) => (document.cookie = "kam_signed_in=" + value + "; path=/")

const refused = (status: number) => async () => Promise.reject(new Refused(status, "no"))

afterEach(() => mark("1"))

describe("Asking who is signed in", () => {
    it("asks nothing without the server's mark, and answers as the server would", async () => {
        mark("; max-age=0")
        const ask = vi.fn(async () => "me")
        await expect(whenSignedIn(ask)).rejects.toMatchObject({ status: 401 })
        expect(ask).not.toHaveBeenCalled()
    })

    it("asks with the mark", async () => {
        expect(await whenSignedIn(async () => "me")).toBe("me")
    })

    it("drops a mark that has no session behind it, and keeps it when kam can't be reached", async () => {
        await expect(whenSignedIn(refused(0))).rejects.toMatchObject({ status: 0 })
        expect(document.cookie).toContain("kam_signed_in=1")
        await expect(whenSignedIn(refused(401))).rejects.toMatchObject({ status: 401 })
        expect(document.cookie).not.toContain("kam_signed_in")
    })
})
