import { useQuery } from "@tanstack/react-query"
import { aiModels, type AIModel } from "../../../../providers/registry"
import { listAIProvidersOptions } from "../../../../shared/api/hooks/pilot"

// The AI providers that Pilot can use, from providers/ai, and how kam writes tokens and costs.

const compact = new Intl.NumberFormat("en-US", { notation: "compact", maximumFractionDigits: 1 })

/** A number of tokens, such as 2M tokens. */
export const tokens = (count: number) => compact.format(count) + " tokens"

/** A cost that a provider reported, in dollars. */
export const dollars = (amount: number) => "$" + amount.toFixed(amount > 0 && amount < 0.01 ? 4 : 2)

export const aiProviders = aiModels

export type AIProviderPage = AIModel

/** Why a provider failed the last time. */
export const failures = {
    "": "",
    key: "It rejected the key.",
    balance: "There is no balance left, or the spending limit set there is reached.",
    busy: "Its limit was reached.",
    model: "It does not have the model.",
    down: "It did not answer.",
}

export const nameOf = (kind: string) => aiProviders.find((one) => one.id === kind)?.label ?? kind

export const useAIProviders = (enabled = true) => useQuery({ ...listAIProvidersOptions(), enabled })
