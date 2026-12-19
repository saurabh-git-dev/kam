import type { JSONContent } from "@tiptap/core"

const items = new Set(["listItem", "taskItem"])

/** Gives an empty list item ("4." alone on its line) the paragraph every item starts with. The list parser leaves it out, and saving such an item fails. */
export function filledItems(node: JSONContent): JSONContent {
    if (items.has(node.type ?? "") && !node.content?.length)
        return { ...node, content: [{ type: "paragraph" }] }
    return node.content ? { ...node, content: node.content.map(filledItems) } : node
}
