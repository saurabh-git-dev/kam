const entities: Record<string, string> = {
    amp: "&",
    lt: "<",
    gt: ">",
    quot: '"',
    apos: "'",
    nbsp: " ",
}

/** Markdown as one line of plain text, for a preview that has no room for its formatting. */
export const plainText = (text: string) =>
    text
        .replace(/!?\[([^\]\n]*)\]\([^)\n]*\)/g, "$1")
        .replace(/^\s*(?:[-+*]|\d+\.)\s+/gm, "")
        .replace(/(?<!\\)[*`>~]+|(?<![&\\])#+/g, "")
        // The editor writes a typed & or < as an entity and escapes markdown's marks, such as \_: show them as typed.
        .replace(/\\([!-/:-@[-`{-~])/g, "$1")
        .replace(/&(amp|lt|gt|quot|apos|nbsp|#\d+);/g, (all, name: string) =>
            name.startsWith("#")
                ? String.fromCodePoint(Number(name.slice(1)))
                : (entities[name] ?? all),
        )
        .replace(/\s+/g, " ")
        .trim()
