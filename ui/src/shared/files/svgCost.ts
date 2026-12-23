const maxCost = 300_000
const maxNested = 200
const maxStops = 1_000

const links = (value: string | null) =>
    [...(value ?? "").matchAll(/url\(\s*["']?#([^\s"'()]+)/gi)].map(([, id]) => id)
const isGradient = (element?: Element | null) => !!element?.localName.endsWith("Gradient")
const tooComplex = () => Error("This picture is too complex.")

const layers = { "clip-path": 10, mask: 100, filter: 0 }
/** An element hands these on to everything in it. */
const paints = ["fill", "stroke", "marker-start", "marker-mid", "marker-end"]

/** The steps of a filter work on every pixel. The prices follow what they took in Chrome. */
const steps: Record<string, number> = {
    feGaussianBlur: 5_000,
    feDropShadow: 5_000,
    feDiffuseLighting: 2_000,
    feSpecularLighting: 2_000,
    feDisplacementMap: 2_000,
}
function stepCost(step: Element) {
    if (step.localName !== "feTurbulence") return steps[step.localName] ?? 200
    return 25_000 * Math.max(1, Number(step.getAttribute("numOctaves")) || 1)
}

/** A browser draws a step again for each step that reads it, so a few steps that read one twice never end. */
function filterCost(filter: Element) {
    const results = new Map<string, number>()
    let before = 0
    // A name that is not a result is the step before, except for the drawing itself.
    const read = (step: Element, name: string) => {
        const input = step.getAttribute(name) ?? ""
        return input === "SourceGraphic" || input === "SourceAlpha"
            ? 0
            : (results.get(input) ?? before)
    }
    for (const step of filter.children) {
        let cost = stepCost(step) + read(step, "in")
        if (/^fe(Blend|Composite|DisplacementMap)$/.test(step.localName)) cost += read(step, "in2")
        for (const node of step.children)
            if (node.localName === "feMergeNode") cost += read(node, "in")
        before = cost
        if (before > maxCost) throw tooComplex()
        results.set(step.getAttribute("result") ?? "", before)
    }
    return before
}

const sum = (text: string) =>
    (text.match(/\d*\.?\d+(?:e[-+]?\d+)?/gi) ?? []).reduce((all, one) => all + Number(one), 0)

/** Roughly how long the outline of a shape can be. */
function outline(shape: Element) {
    if (/^(text|textPath|tspan)$/.test(shape.localName)) return Infinity
    if (/^(path|polyline|polygon)$/.test(shape.localName)) {
        const geometry = shape.getAttribute("d") ?? shape.getAttribute("points") ?? ""
        // These two draw as far as the numbers before them say, without a number of their own.
        const silent = geometry.match(/[zt]/gi)?.length ?? 0
        return sum(geometry) * (1 + silent)
    }
    if (!/^(rect|circle|ellipse|line)$/.test(shape.localName)) return 0
    const sizes = ["width", "height", "r", "rx", "ry", "x1", "x2", "y1", "y2"]
        .map((name) => shape.getAttribute(name) ?? "")
        .join(" ")
    // Other units have a length that is not known here.
    return /[a-df-z%]/i.test(sizes.replaceAll("px", "")) ? Infinity : sum(sizes)
}

/** Every dash is a shape of its own, and a dash can be as short as the file likes. */
function dashCost(value: string | null, length: number) {
    if (!value || /^\s*none\s*$/i.test(value) || !length) return 0
    const text = value.replaceAll("px", "")
    if (/[^\d.e\s,+-]/i.test(text)) return Infinity
    const dash = sum(text)
    return dash ? length / dash / 5 : 0
}

/**
 * Refuses a picture that would hang the page while it is drawn. Ten elements that each use the one before ten times
 * are ten billion shapes. The cost is a rough upper limit, not a measure.
 */
export function checkCost(picture: Element) {
    const byId = new Map<string, Element>()
    for (const one of picture.querySelectorAll("[id]")) if (!byId.has(one.id)) byId.set(one.id, one)

    const repeats = (element: Element) =>
        paints.some((name) =>
            links(element.getAttribute(name)).some(
                (id) => byId.has(id) && !isGradient(byId.get(id)),
            ),
        )
    // What these show takes its paints and dashes from around them, not from where they are used, so count() would
    // miss those. `inside` is a marker or pattern, whose own markers and patterns would multiply.
    function checkPlace(element: Element, around: boolean, inside: boolean) {
        if (around && /^(marker|pattern|mask|clipPath)$/.test(element.localName)) throw tooComplex()
        const repeating = repeats(element)
        const within = inside || /^(marker|pattern)$/.test(element.localName)
        if (repeating && within) throw tooComplex()
        const handedOn = around || repeating || element.hasAttribute("stroke-dasharray")
        for (const child of element.children) checkPlace(child, handedOn, within)
    }
    checkPlace(picture, false, false)

    /** `points` is where markers can stand, and `length` what dashes can cover. */
    type Cost = { total: number; points: number; length: number; nested: number }
    const known = new Map<Element, Cost | "counting">()

    function count(element: Element): Cost {
        const before = known.get(element)
        if (before === "counting") throw Error("This picture shows itself.")
        if (before) return before
        known.set(element, "counting")
        if (isGradient(element) && element.childElementCount > maxStops) throw tooComplex()

        const geometry = element.getAttribute("d") ?? element.getAttribute("points") ?? ""
        const cost: Cost = {
            total: 1 + geometry.length / 10,
            points: geometry.length + 1,
            length: outline(element),
            nested: 0,
        }
        function find(target?: Element | null) {
            if (!target) return { total: 0, points: 0, length: 0 }
            const found = count(target)
            cost.nested = Math.max(cost.nested, found.nested)
            return found
        }
        function show(target?: Element | null) {
            const found = find(target)
            cost.total += found.total
            cost.points += found.points
            cost.length += found.length
        }
        for (const child of element.childNodes)
            if (child instanceof Element) show(child)
            else cost.total += child.nodeValue?.length ?? 0
        if (element.localName === "filter") cost.total += filterCost(element)
        // A group that is seen through is drawn apart first.
        if (element.childElementCount && element.hasAttribute("opacity")) cost.total += 20
        show(byId.get(element.getAttribute("href")?.slice(1) ?? ""))
        for (const [name, price] of Object.entries(layers))
            for (const id of links(element.getAttribute(name))) {
                cost.total += price
                show(byId.get(id))
            }
        cost.total += dashCost(element.getAttribute("stroke-dasharray"), cost.length)
        for (const name of paints)
            for (const id of links(element.getAttribute(name))) {
                const target = byId.get(id)
                const { total } = find(target)
                if (name === "marker-mid") cost.total += cost.points * total
                else if (!isGradient(target)) cost.total *= 1 + total
            }

        cost.nested++
        if (!(cost.total <= maxCost) || cost.nested > maxNested) throw tooComplex()
        known.set(element, cost)
        return cost
    }
    count(picture)
}
