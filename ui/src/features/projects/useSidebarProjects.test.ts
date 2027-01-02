import { describe, expect, it } from "vitest"
import { inSidebarOrder } from "./useSidebarProjects"

const projects = ["a", "b", "c", "d"].map((id) => ({ id }))
const ids = (list: { id: string }[]) => list.map((one) => one.id).join("")

describe("the sidebar's projects", () => {
    it("keep the list's order when nothing is chosen", () => {
        expect(ids(inSidebarOrder(projects, {}))).toBe("abcd")
    })

    it("put the pinned first, then follow the saved order, and leave the hidden out", () => {
        const sidebar = { pinned: ["c"], order: ["d", "c", "b"], hidden: ["a"] }
        expect(ids(inSidebarOrder(projects, sidebar))).toBe("cdb")
    })

    it("put projects the order doesn't know yet after the ones it does", () => {
        expect(ids(inSidebarOrder(projects, { order: ["c"] }))).toBe("cabd")
    })
})
