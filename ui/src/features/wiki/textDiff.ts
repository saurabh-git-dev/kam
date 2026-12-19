// Differences between two texts, and putting two changed copies of one text together.

export type Change = { kind: "same" | "removed" | "added"; items: string[] }

// Texts that are further apart than this are shown as replaced. Comparing them would take too long.
const furthest = 3000

/** The shortest way from one list to the other (Myers). */
export function diff(from: string[], to: string[]): Change[] {
    let start = 0
    while (start < from.length && start < to.length && from[start] === to[start]) start++
    let end = 0
    while (
        end < from.length - start &&
        end < to.length - start &&
        from[from.length - 1 - end] === to[to.length - 1 - end]
    )
        end++
    const out: Change[] = []
    const add = (kind: Change["kind"], items: string[]) => {
        if (!items.length) return
        const last = out.at(-1)
        if (last?.kind === kind) last.items.push(...items)
        else out.push({ kind, items: [...items] })
    }
    add("same", from.slice(0, start))
    for (const one of middle(
        from.slice(start, from.length - end),
        to.slice(start, to.length - end),
    ))
        add(one.kind, one.items)
    add("same", from.slice(from.length - end))
    return out
}

function middle(a: string[], b: string[]): Change[] {
    if (!a.length || !b.length)
        return [
            { kind: "removed", items: a },
            { kind: "added", items: b },
        ]
    const most = Math.min(a.length + b.length, furthest)
    const far = new Map<number, number>([[1, 0]])
    const trace: Map<number, number>[] = []
    for (let d = 0; d <= most; d++) {
        trace.push(new Map(far))
        for (let k = -d; k <= d; k += 2) {
            const down = k === -d || (k !== d && far.get(k - 1)! < far.get(k + 1)!)
            let x = down ? far.get(k + 1)! : far.get(k - 1)! + 1
            while (x < a.length && x - k < b.length && a[x] === b[x - k]) x++
            far.set(k, x)
            if (x >= a.length && x - k >= b.length) return walk(a, b, trace)
        }
    }
    return [
        { kind: "removed", items: a },
        { kind: "added", items: b },
    ]
}

function walk(a: string[], b: string[], trace: Map<number, number>[]): Change[] {
    const out: Change[] = []
    let x = a.length
    let y = b.length
    for (let d = trace.length - 1; d >= 0; d--) {
        const far = trace[d]
        const k = x - y
        const down = k === -d || (k !== d && far.get(k - 1)! < far.get(k + 1)!)
        const before = down ? k + 1 : k - 1
        const fromX = d === 0 ? 0 : far.get(before)!
        const fromY = d === 0 ? 0 : fromX - before
        while (x > fromX && y > fromY) {
            out.push({ kind: "same", items: [a[--x]] })
            y--
        }
        if (d === 0) break
        if (down) out.push({ kind: "added", items: [b[--y]] })
        else out.push({ kind: "removed", items: [a[--x]] })
    }
    return out.toReversed()
}

export const linesOf = (text: string) => text.split("\n")
/** Words and what is between them, so a changed word stands out in its line. */
export const wordsOf = (line: string) => line.match(/[\p{L}\p{N}_]+|\s+|[^\p{L}\p{N}_\s]/gu) ?? []

export type Part = {
    /** Who changed this part since the text both started from. */
    by: "nobody" | "me" | "them" | "both"
    base: string[]
    mine: string[]
    theirs: string[]
}

/** Puts two changed copies of one text together. Parts that only one side changed need no decision. */
export function merge(base: string, mine: string, theirs: string): Part[] {
    const [b, m, t] = [base, mine, theirs].map(linesOf)
    const inMine = partners(b, m)
    const inTheirs = partners(b, t)
    const parts: Part[] = []
    const add = (part: Omit<Part, "by">) => {
        if (!part.base.length && !part.mine.length && !part.theirs.length) return
        const [was, me, them] = [part.base, part.mine, part.theirs].map(
            (lines) => lines.join("\n") + lines.length,
        )
        const by = me === them ? "nobody" : me === was ? "them" : them === was ? "me" : "both"
        const last = parts.at(-1)
        if (by === "nobody" && last?.by === "nobody") {
            last.base.push(...part.base)
            last.mine.push(...part.mine)
            last.theirs.push(...part.theirs)
        } else parts.push({ by, ...part })
    }
    let i = 0
    let j = 0
    let k = 0
    while (i < b.length || j < m.length || k < t.length) {
        if (i < b.length && inMine.get(i) === j && inTheirs.get(i) === k) {
            add({ base: [b[i++]], mine: [m[j++]], theirs: [t[k++]] })
            continue
        }
        // Up to the next line that all three have.
        let next = i
        while (next < b.length && !(inMine.has(next) && inTheirs.has(next))) next++
        const toMine = next < b.length ? inMine.get(next)! : m.length
        const toTheirs = next < b.length ? inTheirs.get(next)! : t.length
        add({ base: b.slice(i, next), mine: m.slice(j, toMine), theirs: t.slice(k, toTheirs) })
        i = next
        j = toMine
        k = toTheirs
    }
    return parts
}

function partners(from: string[], to: string[]) {
    const out = new Map<number, number>()
    let i = 0
    let j = 0
    for (const change of diff(from, to)) {
        if (change.kind === "same") for (const _ of change.items) out.set(i++, j++)
        else if (change.kind === "removed") i += change.items.length
        else j += change.items.length
    }
    return out
}
