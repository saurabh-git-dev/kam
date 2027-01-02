/** Markdown as one line of plain text, for a preview that has no room for its formatting. */
export const plainText = (text: string) =>
    text
        .replace(/!?\[([^\]\n]*)\]\([^)\n]*\)/g, "$1")
        .replace(/^\s*(?:[-+*]|\d+\.)\s+/gm, "")
        .replace(/[*`#>~]+/g, "")
        .replace(/\s+/g, " ")
        .trim()
