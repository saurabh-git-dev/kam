import { Node } from "@tiptap/core"
import { itemReferenceSyntax } from "./syntax/inline"

/** A work item named in a text, saved as [#ATL-1](item:id). */
export const ItemMention = Node.create({
    name: "itemReference",
    group: "inline",
    inline: true,
    atom: true,
    addAttributes: () => ({
        item: { default: "", parseHTML: (el) => el.getAttribute("data-item") },
        label: {
            default: "",
            parseHTML: (el) => el.getAttribute("data-label") ?? el.textContent?.replace(/^#/, ""),
        },
    }),
    // A shown reference is a link with its title; copied from a page, it becomes a reference again.
    parseHTML: () => [{ tag: "span[data-item]" }, { tag: "a[data-item]", priority: 60 }],
    renderHTML: ({ node }) => [
        "span",
        { "data-item": node.attrs.item, class: "mention" },
        "#" + node.attrs.label,
    ],
    renderText: ({ node }) => "#" + node.attrs.label,
    markdownTokenizer: itemReferenceSyntax.tokenizer,
    parseMarkdown: itemReferenceSyntax.parse,
    renderMarkdown: (node) => "[#" + node.attrs?.label + "](item:" + node.attrs?.item + ")",
})
