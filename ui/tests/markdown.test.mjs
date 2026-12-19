import test, { after } from "node:test"
import assert from "node:assert/strict"
import { fileURLToPath } from "node:url"
import { createElement } from "react"
import { renderToStaticMarkup } from "react-dom/server"
import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { createServer } from "vite"

globalThis.location ??= new URL("http://localhost/")
const vite = await createServer({
    root: fileURLToPath(new URL("../", import.meta.url)),
    configFile: false,
    esbuild: { jsx: "automatic" },
    server: { middlewareMode: true, hmr: false, watch: null },
    optimizeDeps: { noDiscovery: true },
    ssr: { noExternal: ["@kam/ui"] },
})
after(() => vite.close())
const { Markdown, parseMarkdown, markdown } = await vite.ssrLoadModule(
    "/src/shared/editor/Markdown.tsx",
)
// Lines of code that links point to load through queries, so text renders inside a query client.
const queries = new QueryClient()
const shown = (props) =>
    renderToStaticMarkup(
        createElement(QueryClientProvider, { client: queries }, createElement(Markdown, props)),
    )
const render = (text) => shown({ text })

test("Wiki and work item content survives rich text and Markdown conversion", () => {
    const input = [
        "## Release notes",
        "",
        "**Résumé** and [guide](https://example.org/)",
        "",
        "- [x] Ship",
        "- [ ] Next",
        "",
        "|Area|Status|",
        "|---|---|",
        "|Docs|Reviewed|",
        "",
        "```ts",
        "const x = 42",
        "```",
    ].join("\n")
    for (const text of [input, markdown.serialize(parseMarkdown(input))]) {
        const html = render(text)
        for (const part of [
            "<h2>Release notes",
            "<strong>Résumé",
            'href="https://example.org/"',
            "checked=",
            "<table",
            "Reviewed",
            '<code class="language-ts">',
        ]) {
            assert.ok(html.includes(part), part)
        }
        // Code is coloured by its language, so its words sit in separate spans; the text itself must survive.
        const code = html
            .match(/<code class="language-ts">(.*?)<\/code>/s)[1]
            .replace(/<[^>]+>/g, "")
        assert.equal(code, "const x = 42")
    }
})

test("raw HTML stays text and unsupported link protocols are not clickable", () => {
    const html = render(
        '<script>alert(1)</script>\n\n[link](javascript:alert)\n\n<img src=x onerror="alert(1)">',
    )
    assert.doesNotMatch(html, /<script|<img|href=/i)
    assert.match(html, /&lt;script&gt;/)
})

const pilot = (text) => shown({ text, pilot: true })
const link = (n) => `[f.js:${n}](https://github.com/team/shop/blob/0123456789abcdef/f.js#L${n})`
const places = (html) => html.match(/data-slot="code-lines-anchor"/g)?.length ?? 0

test("a link of Pilot to a line or lines of code names only the host and the repository", () => {
    const at = "http://git.example.test/team/shop/src/commit/f5800fdd4f77/src/basket.js#L12"
    for (const name of ["basket.js:12", "src/basket.js:12", "basket.js:12–17", "basket.js:12-17"]) {
        assert.match(pilot(`[${name}](${at})`), /\(git\.example\.test\/team\/shop\)/, name)
    }
    // Another line, or another file, keeps the whole address.
    for (const name of ["basket.js:13", "basket.js:13–17", "page.js:12"]) {
        assert.ok(pilot(`[${name}](${at})`).includes("(" + at + ")"), name)
    }
})

test("Pilot's links to lines of code show the first five, and a button for the rest", () => {
    const lines = (count) => Array.from({ length: count }, (_, i) => link(i + 1)).join("\n\n")
    assert.equal(places(shown({ text: lines(7), pilot: true })), 5)
    assert.match(shown({ text: lines(7), pilot: true }), /Show 2 more code previews/)
    assert.doesNotMatch(shown({ text: lines(5), pilot: true }), /more code preview/)
    // Other text shows them all, at most three to a paragraph.
    assert.equal(places(shown({ text: lines(7) })), 7)
    assert.equal(places(shown({ text: [1, 2, 3, 4].map(link).join(" and ") })), 3)
})

test("a comment copied as Markdown and pasted back saves the same Markdown", async () => {
    const { pastedMarkdown, exactly } = await vite.ssrLoadModule(
        "/src/shared/editor/looseMarkdown.ts",
    )
    const comment = [
        "[@Local Admin](person:0616ef16-1234-4abc-8def-0123456789ab) **please** check:",
        "",
        "- the first part",
        "- [#ATL-215](item:1a2b3c4d-1234-4abc-8def-0123456789ab) and `code`",
    ].join("\n")
    const content = pastedMarkdown(comment)
    assert.ok(content, "read as Markdown")
    const types = JSON.stringify(content)
    for (const node of ['"mention"', '"itemReference"', '"bulletList"', '"bold"', '"code"'])
        assert.ok(types.includes(node), node)
    assert.equal(exactly({ type: "doc", content }), comment)
    // Text without Markdown is pasted line for line, as the browser does.
    assert.equal(pastedMarkdown("first line\nsecond line"), undefined)
})

test("keys in Pilot's text copy as references, except in code, links and keys nobody could open", async () => {
    const { withItemReferences } = await vite.ssrLoadModule("/src/shared/editor/pilotText.ts")
    const a = "1a2b3c4d-1234-4abc-8def-0123456789ab"
    const b = "2a2b3c4d-1234-4abc-8def-0123456789ab"
    const ids = new Map([
        ["ATL-210", a],
        ["ATL-191", b],
    ])
    const text = [
        "**ATL-210** depends on ATL-191; ATL-999 is not yours.",
        "",
        "- see `ATL-210` and [the item](https://example.org/ATL-191)",
        "",
        "```",
        "ATL-210",
        "```",
    ].join("\n")
    assert.equal(
        withItemReferences(text, ids),
        [
            `**[#ATL-210](item:${a})** depends on [#ATL-191](item:${b}); ATL-999 is not yours.`,
            "",
            "- see `ATL-210` and [the item](https://example.org/ATL-191)",
            "",
            "```",
            "ATL-210",
            "```",
        ].join("\n"),
    )
    const { pastedMarkdown } = await vite.ssrLoadModule("/src/shared/editor/looseMarkdown.ts")
    assert.ok(
        JSON.stringify(pastedMarkdown(withItemReferences(text, ids))).includes('"itemReference"'),
    )
})
