// Text as the editor reads it from Markdown: the same entities decoded, and runs with the same marks joined.

const named: Record<string, string> = { lt: "<", gt: ">", quot: '"', amp: "&" }
// Numbers from 128 to 159 name the characters of Windows-1252, as browsers read them.
const windows1252 = new Map([
    [128, 8364],
    [130, 8218],
    [131, 402],
    [132, 8222],
    [133, 8230],
    [134, 8224],
    [135, 8225],
    [136, 710],
    [137, 8240],
    [138, 352],
    [139, 8249],
    [140, 338],
    [142, 381],
    [145, 8216],
    [146, 8217],
    [147, 8220],
    [148, 8221],
    [149, 8226],
    [150, 8211],
    [151, 8212],
    [152, 732],
    [153, 8482],
    [154, 353],
    [155, 8250],
    [156, 339],
    [158, 382],
    [159, 376],
])

function character(code: number) {
    if (code === 0 || code > 0x10ffff || (code >= 0xd800 && code <= 0xdfff)) return "\uFFFD"
    return String.fromCodePoint(windows1252.get(code) ?? code)
}

/** In one pass, so a decoded "&#38;" is not read again. */
export const decodeEntities = (text: string) =>
    text.replace(
        /&(?:#(\d{1,7})|#[xX]([0-9a-fA-F]{1,6})|(lt|gt|quot|amp));/g,
        (_, decimal?: string, hex?: string, name?: string) =>
            decimal !== undefined
                ? character(Number(decimal))
                : hex !== undefined
                  ? character(parseInt(hex, 16))
                  : named[name!],
    )

type Mark = { type: string; attrs?: Record<string, unknown> }

function sameAttrs(a?: Record<string, unknown>, b?: Record<string, unknown>) {
    if (a === b) return true
    if (!a || !b) return false
    const keys = Object.keys(a)
    return (
        keys.length === Object.keys(b).length &&
        keys.every((key) => Object.hasOwn(b, key) && Object.is(a[key], b[key]))
    )
}

export function marksEqual(a: Mark[], b: Mark[]) {
    if (a.length !== b.length) return false
    const used = b.map(() => false)
    return a.every((mark) => {
        const at = b.findIndex(
            (other, i) =>
                !used[i] && mark.type === other.type && sameAttrs(mark.attrs, other.attrs),
        )
        if (at < 0) return false
        used[at] = true
        return true
    })
}
