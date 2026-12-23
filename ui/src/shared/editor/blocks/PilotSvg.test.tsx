import { render, screen } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { beforeEach, describe, expect, it, vi } from "vitest"
import { Markdown } from "../Markdown"

const rect =
    '<rect x="10" y="10" width="180" height="80" rx="8" fill="#4F86F7" stroke="#1E3A8A" stroke-width="2"/>'
const source = `<svg xmlns="http://www.w3.org/2000/svg" width="200" height="100" viewBox="0 0 200 100">\n  ${rect}\n</svg>`
const answer = (code: string, language = "svg") => "```" + language + "\n" + code + "\n```"

const drawn = () => decodeURIComponent(screen.getByRole("img").getAttribute("src")!)

beforeEach(() => {
    HTMLElement.prototype.showPopover = vi.fn()
})

describe("SVG code in an answer from Pilot", () => {
    it("is a picture that says where it is from, with its source a click away", async () => {
        const user = userEvent.setup()
        render(<Markdown text={"Here is one:\n\n" + answer(source) + "\n\nMore."} pilot />)
        expect(drawn()).toMatch(/^data:image\/svg\+xml;charset=utf-8,<svg.*<rect .*fill="#4F86F7"/)
        expect(document.querySelector("rect[fill='#4F86F7'], pre")).toBeNull()
        expect(screen.getByText("Drawn from Pilot's answer")).toBeTruthy()

        await user.click(screen.getByRole("button", { name: "Copy source" }))
        expect(await navigator.clipboard.readText()).toBe(source)
        await user.click(screen.getByRole("button", { name: "Show source" }))
        expect(document.querySelector("pre")?.textContent).toBe(source)
    })

    it.each([
        ["xml", '<?xml version="1.0"?>\n' + source],
        ["html", `<svg width="9" height="9">${rect}</svg>`],
        ["SVG", `<svg>${rect}</svg>`],
    ])("is a picture when it is marked as %s", (language, code) => {
        render(<Markdown text={answer(code, language)} pilot />)
        expect(drawn()).toContain("<rect")
    })

    it("holds nothing that runs, links or loads", () => {
        const hostile = `<svg onload="alert(1)"><script>alert(1)</script><a href="https://evil.example">${rect}</a><image href="https://evil.example/x.png"/><rect fill="url(https://evil.example/x)"/></svg>`
        render(<Markdown text={answer(hostile)} pilot />)
        expect(drawn()).not.toMatch(/alert|evil|script|onload|<a|<image/)
        expect(document.querySelector("script, image")).toBeNull()
    })

    it("stays code with a note when it is refused", () => {
        render(<Markdown text={answer("<!DOCTYPE svg>" + source)} pilot />)
        expect(screen.queryByRole("img")).toBeNull()
        expect(screen.getByText(/can’t be shown safely/)).toBeTruthy()
        expect(document.querySelector("pre")).toBeTruthy()
    })

    it("stays code while it is written, in another language, and when a person wrote it", () => {
        const { rerender } = render(<Markdown text={"```svg\n" + source} pilot />)
        expect(screen.queryByRole("img")).toBeNull()
        rerender(<Markdown text={answer("<p>Hi</p>", "html")} pilot />)
        expect(screen.queryByRole("img")).toBeNull()
        rerender(<Markdown text={answer(source)} />)
        expect(screen.queryByRole("img")).toBeNull()
        expect(document.querySelector("pre")?.textContent).toBe(source)
    })
})
