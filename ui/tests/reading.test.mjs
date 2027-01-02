// Shown text is read without the editor. It must read every text as the editor does, or a page would show one thing
// and the editor open another.
import test, { after } from "node:test"
import assert from "node:assert/strict"
import { fileURLToPath } from "node:url"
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
const { markdown } = await vite.ssrLoadModule("/src/shared/editor/editorMarkdown.ts")
const { readMarkdown } = await vite.ssrLoadModule("/src/shared/editor/reading/index.ts")

const person = "[@Alex Rivera](person:0b5f2c1e-3a4d-4e5f-8a9b-0c1d2e3f4a5b)"
const item = "[#ATL-12](item:1a2b3c4d-5e6f-4a1b-8c9d-0e1f2a3b4c5d)"
const file = "![notes.pdf](file:2b3c4d5e-6f7a-4b1c-9d0e-1f2a3b4c5d6e)"
const blocks = [
    "# Title\n\nSome **bold**, *italic*, ~~gone~~ and `code`.",
    "###### Six\n####### seven",
    "Line one\nline two\n\n\n\nAfter gaps",
    'A [link](https://example.org/ "Title") and <https://auto.example/> and www.example.com',
    "**bold *both* bold** and ***all*** and _under_",
    "- one\n- two\n  - nested\n    - deeper\n- three",
    "* star\n+ plus",
    "1. one\n2. two\n   1. inner\n3. three",
    "3. starts at three\n4. four",
    "a. letter\nb. second",
    "i. roman\nii. two\niii. three",
    "1) paren\n2) two",
    "1. item\n\n   more in item\n\n2. next",
    "1. item\n   - bullet inside\n2. next",
    "1. item\nlazy line\n2. next",
    "- [ ] open\n- [x] done\n  - [ ] nested task\n- [X] upper",
    "- plain\n- [ ] task after plain\n- back to plain",
    "- [ ] task\n  with more\n\n  and a paragraph\n- [x] done",
    "- [ ] task\n  ```\n  code\n  ```",
    "- loose\n\n- list",
    "-\n- empty item above",
    "4.\n5. empty ordered",
    "- # heading in item",
    "> quote\n> more\n>\n> > nested",
    "> [!NOTE]\n> A note\n> - with list",
    "> [!warning]\n> careful",
    "> [!TIP]",
    "<details>\n<summary>More &amp; less</summary>\n\nHidden **text**\n\n</details>",
    "<details open>\n<summary>Open</summary>\n\n```\n</details>\n```\n\n</details>\nafter",
    "<details>\nno end",
    "```js\nconst a = 1\n```",
    "~~~\ntilde\n~~~",
    "    indented code",
    "```mermaid\nflowchart LR\n  A --> B\n```",
    "```\nunfinished",
    "| A | B |\n|:--|--:|\n| `a|b` | **x** |\n| c | d |",
    "| A | B |\n|---|:-:|\n| 1 | 2 |",
    "a | b\n--|--\n1 | 2",
    "---\n\n***\n\n___",
    "Text with $x^2$ and $$\\frac{a}{b}$$ inline",
    "$$\nE = mc^2\n$$",
    "Prices $5 and $10, $HOME/$USER",
    "Ticked $`a+b`$x",
    "Mention " + person + " and " + item + " and " + file,
    'Image ![pic](https://example.org/a.png) and ![](http://x.example/b.png "t")',
    "Relative ![pic](a.png) stays",
    "Entities &amp; &lt;b&gt; &#38; &#x41; &#150; &copy; &nbsp;",
    "&nbsp;",
    "<b>html</b> <div>block</div>\n\n<span data-item=1>x</span>",
    "Escapes \\* \\_ \\` \\\\",
    "Hard  \nbreak and soft\nbreak",
    "[ref][1]\n\n[1]: https://example.org/",
    "Setext\n===\n\nTwo\n---",
    "- a\n\n\n- b",
    "Trailing\n\n",
    "",
    "   ",
    "> quote\n\n\n\nafter",
    "1. a\n   ```\n   code\n   ```\n2. b",
    "- [ ] " + person + " " + item,
    "Footnote-like [^1] and ~single~ tilde",
    "| only | header |\n|---|---|",
    "Text\n- list right after",
    "Text\n1. ordered right after",
]

test("Stored Markdown reads the same without the editor", () => {
    const texts = [...blocks, blocks.join("\n\n"), blocks.join("\n")]
    for (const text of texts) {
        const editor = JSON.parse(JSON.stringify(markdown.parse(text)))
        const shown = JSON.parse(JSON.stringify(readMarkdown(text)))
        assert.deepEqual(shown, editor, "read differently: " + JSON.stringify(text))
    }
})
