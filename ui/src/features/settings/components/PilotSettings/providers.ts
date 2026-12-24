import { useQueries } from "@tanstack/react-query"
import { aiModels, type AIModel } from "../../../../providers/registry"
import { listAccountsOptions } from "../../../../shared/api/hooks/ai"

const compact = new Intl.NumberFormat("en-US", { notation: "compact", maximumFractionDigits: 1 })

/** A count in a few characters, such as 1.2K, for a table whose column says what it counts. */
export const count = (n: number) => compact.format(n)

export const tokens = (n: number) => count(n) + " tokens"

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

/** Which AI providers have an account that is on, by kind. */
export const useAIProvidersOn = (enabled = true) =>
    useQueries({
        queries: aiProviders.map((one) => ({ ...listAccountsOptions(one.id), enabled })),
        combine: (results) =>
            Object.fromEntries(
                aiProviders.map((one, i) => [
                    one.id,
                    !!results[i].data?.some((account) => account.enabled),
                ]),
            ),
    })
