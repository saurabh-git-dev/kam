import { itemsWithKeys } from "./ItemReferences"

const key = /\b([A-Z][A-Z0-9]*-\d+)\b/g
// Parts where a key stays as it is: code blocks, inline code, links, and addresses.
const kept =
    /(^|\n)(`{3,}|~{3,})[^\n]*\n[\s\S]*?(\n\2[^\n]*(?=\n|$)|$)|`+[^`]*`+|!?\[[^\]\n]*\]\([^)\n]*\)|<[^>\n]*>|https?:\/\/\S+/g

/**
 * Pilot's text names work items by their plain keys, which only its replies show as items. Copied elsewhere, each key
 * the copier can open becomes the reference the editor writes for #, so it pastes back as the same item.
 */
export function withItemReferences(text: string, ids: Map<string, string>) {
    if (!ids.size) return text
    let out = ""
    let last = 0
    const swap = (part: string) =>
        part.replace(key, (found) =>
            ids.has(found) ? `[#${found}](item:${ids.get(found)})` : found,
        )
    for (const match of text.matchAll(kept)) {
        out += swap(text.slice(last, match.index)) + match[0]
        last = match.index + match[0].length
    }
    return out + swap(text.slice(last))
}

/** Pilot's text as Markdown to copy, with the keys of the work items this person can open as references. */
export async function pilotMarkdown(text: string) {
    const keys = [...new Set(text.match(key))].slice(0, 50)
    const items = keys.length ? await itemsWithKeys(keys).catch(() => []) : []
    return withItemReferences(
        text,
        new Map(items.map((item) => [item.projectKey + "-" + item.number, item.id])),
    )
}
