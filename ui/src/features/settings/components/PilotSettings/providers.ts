import { useQuery } from "@tanstack/react-query"
import { aiModels, type AIModel } from "../../../../providers/registry"
import { listAIProvidersOptions } from "../../../../shared/api/hooks/pilot"

const compact = new Intl.NumberFormat("en-US", { notation: "compact", maximumFractionDigits: 1 })

export const tokens = (count: number) => compact.format(count) + " tokens"

export const dollars = (amount: number) => "$" + amount.toFixed(amount > 0 && amount < 0.01 ? 4 : 2)

export const aiProviders = aiModels

export type AIProviderPage = AIModel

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
