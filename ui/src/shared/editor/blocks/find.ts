/**
 * Where the first real match in a text starts, or -1. Marked cuts a paragraph wherever this says a block starts, so it
 * must not point at something that only looks like one.
 */
export function firstMatch(
    src: string,
    start: RegExp,
    whole: RegExp | ((src: string) => unknown),
    paragraph = false,
) {
    const end = paragraph ? src.search(/\n[ \t]*\n/) : -1
    for (const found of (end < 0 ? src : src.slice(0, end)).matchAll(start)) {
        const rest = src.slice(found.index)
        if (typeof whole === "function" ? whole(rest) : whole.test(rest)) return found.index
    }
    return -1
}
