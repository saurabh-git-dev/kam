import type { Model, ModelInput, ReadableFiles } from "@kam/api"

/** What the registry is sent back when one thing of a model changes: everything else as it was. */
export const inputOf = (m: Model): ModelInput => ({
    name: m.name,
    contextWindow: m.contextWindow ?? undefined,
    maxInputTokens: m.maxInputTokens ?? undefined,
    maxOutputTokens: m.maxOutputTokens ?? undefined,
    compactAt: m.compactAt ?? undefined,
    effortLevels: m.effortLevels ?? undefined,
    tools: m.tools ?? undefined,
    reads: m.reads ?? undefined,
    inputPrice: m.inputPrice ?? undefined,
    outputPrice: m.outputPrice ?? undefined,
    cacheReadPrice: m.cacheReadPrice ?? undefined,
    cacheWritePrice: m.cacheWritePrice ?? undefined,
    priceTiers: m.priceTiers,
    builtinTools: m.builtinTools ?? undefined,
    enabled: m.enabled,
})

export const imageTypes = ["image/png", "image/jpeg", "image/gif", "image/webp"]

export const pdfTypes = ["application/pdf"]

/** Whether a model can be shown any file of these types. */
export const readsAny = (reads: ReadableFiles[], types: string[]) =>
    reads.some((one) => one.types.some((type) => types.includes(type)))

/** What a model reads with these types turned on, without limits, or off. Every other type stays as it was. */
export function withReads(reads: ReadableFiles[], types: string[], on: boolean): ReadableFiles[] {
    const others = reads
        .map((one) => ({ ...one, types: one.types.filter((type) => !types.includes(type)) }))
        .filter((one) => one.types.length > 0)
    return on ? [...others, { types }] : others
}

/** Only a model with an input and an output price can be on. */
export const priced = (m: { inputPrice?: number | null; outputPrice?: number | null }) =>
    m.inputPrice != null && m.outputPrice != null

export const noPrice = "Set the input and output price first."

const compact = new Intl.NumberFormat("en-US", { notation: "compact", maximumFractionDigits: 1 })

/** One line on a model: its name at the provider, its window and its prices for a million tokens. */
export function aboutModel(m: Model) {
    const parts = [m.model]
    if (m.contextWindow) parts.push(compact.format(m.contextWindow) + " window")
    parts.push(priced(m) ? "$" + m.inputPrice + " in · $" + m.outputPrice + " out" : "No price")
    const web = (m.builtinTools ?? []).map((one) =>
        one.name === "web_search" ? "search" : "fetch",
    )
    if (web.length > 0) parts.push("Web " + web.join(" and "))
    return parts.join(" · ")
}
