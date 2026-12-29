import type { Model, ModelInput } from "@kam/api"

/** What the registry is sent back when one thing of a model changes: everything else as it was. */
export const inputOf = (m: Model): ModelInput => ({
    name: m.name,
    contextWindow: m.contextWindow ?? undefined,
    maxInputTokens: m.maxInputTokens ?? undefined,
    maxOutputTokens: m.maxOutputTokens ?? undefined,
    compactAt: m.compactAt ?? undefined,
    effortLevels: m.effortLevels ?? undefined,
    tools: m.tools ?? undefined,
    vision: m.vision ?? undefined,
    inputPrice: m.inputPrice ?? undefined,
    outputPrice: m.outputPrice ?? undefined,
    cacheReadPrice: m.cacheReadPrice ?? undefined,
    cacheWritePrice: m.cacheWritePrice ?? undefined,
    priceTiers: m.priceTiers,
    builtinTools: m.builtinTools ?? undefined,
    enabled: m.enabled,
})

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
