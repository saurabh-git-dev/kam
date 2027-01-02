import test, { after } from "node:test"
import assert from "node:assert/strict"
import { fileURLToPath } from "node:url"
import { createElement } from "react"
import { renderToStaticMarkup } from "react-dom/server"
import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { createServer } from "vite"

const vite = await createServer({
    root: fileURLToPath(new URL("../", import.meta.url)),
    configFile: false,
    esbuild: { jsx: "automatic" },
    server: { middlewareMode: true, hmr: false, watch: null },
    optimizeDeps: { noDiscovery: true },
    ssr: { noExternal: ["@kam/ui"] },
})
after(() => vite.close())
const { Markdown, parseMarkdown } = await vite.ssrLoadModule("/src/shared/editor/Markdown.tsx")
const { markdown } = await vite.ssrLoadModule("/src/shared/editor/editorMarkdown.ts")
// Lines of code that links point to load through queries, so text renders inside a query client.
const queries = new QueryClient()
const html = (text, pilot) =>
    renderToStaticMarkup(
        createElement(
            QueryClientProvider,
            { client: queries },
            createElement(Markdown, { text, pilot }),
        ),
    )
const again = (text) => markdown.serialize(parseMarkdown(text))
const formulas = (text) => [...html(text).matchAll(/data-text="([^"]*)"/g)].map((found) => found[1])

test("every block keeps its Markdown", () => {
    for (const text of [
        "```mermaid\nflowchart LR\n  A --> B\n```",
        "Water is $H_2O$, and $a*b*c$ too.",
        "$$\n\\frac{a}{b}\n$$",
        "> [!WARNING]\n> Mind the **gap**.\n>\n> - one\n> - two",
        "> [!NOTE]\n> > A quote inside.",
        "<details>\n<summary>Old &lt;b&gt; notes &amp; more</summary>\n\nFirst.\n\n```html\n</details>\n```\n\n<details open>\n<summary>Inner</summary>\n\nSecond.\n\n</details>\n\n</details>",
    ]) {
        assert.equal(again(text), text)
        assert.equal(
            again("Before.\n\n" + text + "\n\nAfter."),
            "Before.\n\n" + text + "\n\nAfter.",
        )
    }
})

test("a block right under a line of text is still a block", () => {
    assert.match(html("Text\n$$\nx\n$$\nmore"), /<p>Text<\/p><code class="formula block"/)
    assert.match(html("Text\n> [!tip]\n> Yes\n\nmore"), /<p>Text<\/p><aside[^>]*data-kind="tip"/)
    assert.match(
        html("Text\n<details>\n<summary>More</summary>\nInside\n</details>\nAfter"),
        /<details class="fold"><summary>More/,
    )
})

test("prices, variables and unfinished blocks stay text", () => {
    for (const text of [
        "It costs $5 and $10.",
        "From $5-$10, or US$5/A$6.",
        "echo $HOME/$USER and $A-$B",
        "kill $$\n\nand $$ again",
        "`$x$` is code",
        "\\$x$",
    ]) {
        assert.deepEqual(formulas(text), [], text)
        assert.deepEqual(formulas(again(text)), [], text)
    }
    for (const text of [
        "Text\n$$\nnot closed",
        "Text\n<details>\nnot closed",
        "> [!OTHER]\n> quote",
    ]) {
        assert.doesNotMatch(html(text), /<details|<aside|formula/)
        // Other HTML has always ended a paragraph.
        if (!text.includes("<")) assert.equal((html(text).match(/<p>/g) ?? []).length, 1, text)
    }
})

test("what is only text in the editor does not become a formula", () => {
    const doc = {
        type: "doc",
        content: [{ type: "paragraph", content: [{ type: "text", text: "Write $x$ for x" }] }],
    }
    assert.deepEqual(formulas(markdown.serialize(doc)), [])
    assert.match(html(markdown.serialize(doc)), /Write \$x\$ for x/)
})

const formula = (tex) => ({ type: "formula", attrs: { tex } })
const textNode = (value) => ({ type: "text", text: value })

test("a formula that touches a word is read again", () => {
    const doc = {
        type: "doc",
        content: [
            {
                type: "paragraph",
                content: [
                    textNode("the "),
                    formula("x"),
                    textNode("s"),
                    formula("a-"),
                    formula("b"),
                ],
            },
        ],
    }
    assert.deepEqual(formulas(markdown.serialize(doc)), ["x", "a-", "b"])
})

test("formulas work in a table", () => {
    const text = "| A | B |\n| --- | --- |\n| $x^2$ | $5 |"
    assert.deepEqual(formulas(text), ["x^2"])
    assert.deepEqual(formulas(again(text)), ["x^2"])
})

test("blocks let no HTML through, from Pilot neither", () => {
    const text =
        "<details>\n<summary><img src=x onerror=alert(1)></summary>\n\n<script>x</script>\n\n</details>\n\n$<img src=x>$\n\n```mermaid\n<img src=x>\n```"
    assert.doesNotMatch(html(text), /<img|<script/)
    assert.doesNotMatch(html(text, true), /<img|<script/)
})

test("a diagram from Pilot is drawn once its code block is complete", () => {
    const diagram = "```mermaid\nflowchart LR\n  A --> B\n```"
    for (const text of [
        diagram,
        diagram + "\n\n",
        diagram + "\n\nAnd more, with `code",
        diagram + "\n\n```js\nlet a",
        "~~~mermaid\nA\n~~~",
        "> [!NOTE]\n> ```mermaid\n> A\n> ```",
        "- One\n\n  ```mermaid\n  A\n  ```",
        "<details>\n<summary>More</summary>\n\n" + diagram + "\n\n</details>",
    ])
        assert.match(html(text, true), /class="diagram"/, text)
    for (const text of [
        "```mermaid",
        "```mermaid\nflowchart LR\n  A --",
        "```mermaid\nA\n``",
        "> [!NOTE]\n> ```mermaid\n> A",
        "- One\n\n  ```mermaid\n  A",
        "<details>\n<summary>More</summary>\n\n```mermaid\nA",
    ]) {
        assert.doesNotMatch(html(text, true), /class="diagram"/, text)
        assert.match(html(text, true), /class="code-block"/, text)
    }
    // Only the one that is still being written waits.
    assert.equal(html(diagram + "\n\n```mermaid\nB", true).match(/class="diagram"/g).length, 1)
})

test("the other blocks look the same in an answer from Pilot", () => {
    for (const text of [
        "> [!WARNING]\n> Mind the **gap**.",
        "<details>\n<summary>More</summary>\n\nInside\n\n</details>",
        "- [ ] One\n  - [x] Two",
        "| A | B |\n| :-: | --: |\n| 1 | **2** |",
    ])
        assert.equal(html(text, true), html(text), text)
    const boxes = html("- [ ] One\n- [x] Two", true).match(/<input[^>]*>/g)
    assert.equal(boxes.length, 2)
    for (const box of boxes) assert.match(box, /disabled=""/)
    assert.match(
        html("| A |\n| --: |\n| 1 |", true),
        /<th style="text-align:right">.*<td style="text-align:right">/,
    )
})

test("a long page is read quickly", () => {
    const text =
        "Costs $5 and $6 for <details and $$ things.\n\n> [!no\n\n$$\n\n<details>\n\n".repeat(1000)
    const start = performance.now()
    parseMarkdown(text)
    const took = performance.now() - start
    assert.ok(took < 5000, took + " ms")
})

test("a code link from Pilot names its repository, and any other link its whole address", () => {
    const at = "https://git.example.org/team/shop/src/commit/0123456789abcdef/shop/total.js"
    assert.match(
        html(`[total.js:4](${at}#L4)`, true),
        />total\.js:4 \(git\.example\.org\/team\/shop\)</,
    )
    assert.match(html(`[shop/total.js](${at})`, true), /\(git\.example\.org\/team\/shop\)/)
    for (const [text, link] of [
        ["github.com/team/shop", at],
        ["total.js:5", at + "#L4"],
        ["otal.js", at],
        ["total.js", at + "?to=x"],
    ])
        assert.ok(html(`[${text}](${link})`, true).includes(`(${link})`), text)
})
