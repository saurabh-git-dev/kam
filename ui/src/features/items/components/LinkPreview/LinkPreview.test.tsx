import { afterEach, describe, expect, it } from "vitest"
import { read, warnings } from "./target"

function link(href: string, text = href, around = "kam-prose") {
    const box = document.createElement("div")
    box.className = around
    const a = document.createElement("a")
    a.href = href
    a.textContent = text
    box.append(a)
    document.body.append(box)
    return a
}

afterEach(() => document.body.replaceChildren())

describe("Which links have a preview", () => {
    it("reads a link to a work item in written text", () => {
        const target = read(link(location.origin + "/projects/ATL/?item=ATL-4"))
        expect(target).toMatchObject({ kind: "item", project: "ATL", item: "ATL-4" })
    })

    it("reads a wiki page and another site", () => {
        expect(read(link(location.origin + "/wiki?page=p1"))).toMatchObject({
            kind: "wiki",
            page: "p1",
        })
        expect(read(link("https://example.com/a"))).toMatchObject({ kind: "web" })
    })

    it("leaves out links of the app itself and downloads", () => {
        expect(read(link("https://example.com/a", "a", "menu"))).toBeUndefined()
        const file = link("https://example.com/a.pdf")
        file.setAttribute("download", "")
        expect(read(file)).toBeUndefined()
    })
})

describe("What a careful reader notices", () => {
    it("says when the text names another site than the link", () => {
        expect(warnings(new URL("https://evil.test/"), "bank.com")).toEqual([
            "The text names bank.com, but the link goes to evil.test.",
        ])
    })

    it("says when the connection is not encrypted", () => {
        expect(warnings(new URL("http://example.com/"), "here")).toEqual([
            "The connection to this site is not encrypted.",
        ])
    })
})
