type Declaration = { name: string; value: string; rank: number; order: number }

/** For each property, the declaration that wins. */
type Declarations = Map<string, Declaration>

function add(to: Declarations, one: Declaration) {
    const old = to.get(one.name)
    if (!old || one.rank > old.rank || (one.rank === old.rank && one.order >= old.order))
        to.set(one.name, one)
}

/**
 * Reads the simple rules of a picture's style sheet: for all elements, a type, a class or an id. Everything else,
 * such as @import, @font-face and @media, is left out, and so is every declaration that `allowed` refuses.
 *
 * The work grows with the size of the text only: a hostile file can repeat a rule or a selector very often.
 */
export function cssRules(css: string, allowed: (name: string, value: string) => boolean) {
    // `rank` says how specific the rule is, and `order` where it stood.
    function declarations(body: string, rank: number, order: number): Declarations {
        const found: Declarations = new Map()
        for (const one of body.split(";")) {
            const colon = one.indexOf(":")
            const name = one.slice(0, Math.max(0, colon)).trim().toLowerCase()
            const text = one.slice(colon + 1).trim()
            const strong = /!\s*important$/i.test(text.slice(-30))
            const value = strong ? text.slice(0, text.lastIndexOf("!")).trim() : text
            if (allowed(name, value))
                add(found, { name, value, rank: strong ? rank + 10 : rank, order })
        }
        return found
    }

    const rules = new Map<string, Declarations>()
    const text = css.replace(/\/\*[\s\S]*?(?:\*\/|$)/g, "")
    let start = 0
    let depth = 0
    let nested = false
    let selectors = ""
    let order = 0
    for (const { 0: sign, index } of text.matchAll(/[{};]/g)) {
        if (sign === ";" && depth > 0) continue
        if (sign === "{" && ++depth > 1) {
            nested = true
            continue
        }
        if (sign === "{") selectors = text.slice(start, index)
        if (sign === "}" && depth > 0 && --depth > 0) continue
        if (sign === "}" && !nested && !selectors.includes("@")) {
            order++
            const body = declarations(text.slice(start, index), 0, order)
            for (const one of selectors.split(",")) {
                const selector = one.trim()
                if (!/^(\*|[.#]?[\w-]+)$/.test(selector)) continue
                const rank = { "*": 0, ".": 2, "#": 3 }[selector[0]] ?? 1
                const known: Declarations = rules.get(selector) ?? new Map()
                for (const found of body.values()) add(known, { ...found, rank: found.rank + rank })
                rules.set(selector, known)
            }
        }
        if (sign === "}") {
            nested = false
            selectors = ""
        }
        start = index + 1
    }

    /** What the style sheet and the element's own style say about it. */
    return function of(element: Element) {
        const found: Declarations = new Map()
        const classes =
            element
                .getAttribute("class")
                ?.split(/\s+/)
                .map((name) => "." + name) ?? []
        for (const selector of ["*", element.localName, ...classes, "#" + element.id])
            for (const one of rules.get(selector)?.values() ?? []) add(found, one)
        for (const one of declarations(element.getAttribute("style") ?? "", 4, 0).values())
            add(found, one)
        return found.values()
    }
}
