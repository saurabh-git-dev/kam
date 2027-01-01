import { render } from "@testing-library/react"
import { describe, expect, it } from "vitest"
import { Markdown } from "./Markdown"

const id = "0b6a1c6e-1f43-4c7c-9a8f-6f4e2a1d9c01"

function shown(text: string) {
    const { container } = render(<Markdown text={text} plain />)
    return container.firstElementChild as HTMLElement
}

const html = (text: string) => shown(text).innerHTML
const tinted = (text: string) =>
    [...shown(text).querySelectorAll("span")].map((one) => one.textContent)

describe("Markdown in its plain mode", () => {
    it("formats the marks of a chat message", () => {
        expect(html("**bold** _italic_ ~~gone~~ `a_b`")).toBe(
            "<p><strong>bold</strong> <em>italic</em> <s>gone</s> <code>a_b</code></p>",
        )
        expect(html("one\ntwo")).toBe("<p>one<br>two</p>")
        expect(html("```\na **b**\n```")).toBe("<pre><code>a **b**</code></pre>")
        expect(html("- one\n- two")).toBe("<ul><li>one</li><li>two</li></ul>")
        expect(html("3. c\n4. d")).toBe('<ol start="3"><li>c</li><li>d</li></ol>')
        expect(html("- [x] done")).toBe("<ul><li>☑ done</li></ul>")
        expect(html("> said\n> twice")).toBe("<blockquote><p>said<br>twice</p></blockquote>")
        expect(html("a\\*b\\*c")).toBe("<p>a*b*c</p>")
    })

    it("opens a link in a new tab, and leaves one that is not safe as typed", () => {
        const links = shown("[the log](https://example.test/a_b) and https://example.test/c")
        const [labelled, bare] = links.querySelectorAll("a")
        expect(labelled.textContent).toBe("the log")
        expect(labelled.getAttribute("href")).toBe("https://example.test/a_b")
        expect(labelled.target).toBe("_blank")
        expect(labelled.rel).toBe("noopener noreferrer nofollow")
        expect(bare.getAttribute("href")).toBe("https://example.test/c")
        const unsafe = shown("[press](javascript:alert(1))")
        expect(unsafe.querySelector("a")).toBeNull()
        expect(unsafe.textContent).toBe("[press](javascript:alert(1))")
    })

    it("tints a name after an @", () => {
        expect(tinted("@Alex Rivera hi, ask @kam or @here")).toEqual([
            "@Alex Rivera",
            "@kam",
            "@here",
        ])
        expect(tinted("mail a@example.test, and `@code`")).toEqual([])
    })

    it.each([
        ["a person of kam", `[@Ana Lima](person:${id})`],
        ["a work item", `[#ATL-1](item:${id})`],
        ["a file", `[notes.pdf](file:${id})`],
        ["a picture or a drawing", `![Drawing.excalidraw.png](file:${id})`],
        ["a formula", "$x^2$ and $$\\frac{1}{2}$$"],
        ["a fold", "<details>\n<summary>More</summary>\n\nhidden\n\n</details>"],
        ["a table", "| a | b |\n| - | - |\n| 1 | 2 |"],
        ["a heading", "# Title"],
        ["a rule", "above\n\n---\n\nbelow"],
        ["a page header", "---\ntitle: Plan\n---\ntext"],
        ["HTML", '<img src="/x.png" onerror="run()"> <b>bold</b>'],
    ])("leaves %s as the text it is", (_, text) => {
        const block = shown(text)
        // Line breaks and paragraphs are the only elements that may stand between the characters as typed.
        expect(block.querySelector(":not(p, br, span)")).toBeNull()
        expect(block.textContent?.replaceAll(/\s/g, "")).toBe(text.replaceAll(/\s/g, ""))
    })

    it("shows a diagram and a callout as the code and the quote they are written as", () => {
        const diagram = shown("```mermaid\ngraph TD; A-->B\n```")
        expect(diagram.innerHTML).toBe("<pre><code>graph TD; A--&gt;B</code></pre>")
        const callout = shown("> [!NOTE]\n> mind this")
        expect(callout.querySelector("aside, .callout")).toBeNull()
        expect(callout.textContent).toBe("[!NOTE]mind this")
    })

    it("draws an item's key as text, not as a link", () => {
        expect(shown("see ATL-12").querySelector("a")).toBeNull()
    })
})
