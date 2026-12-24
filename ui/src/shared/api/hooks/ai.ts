// The AI service: each provider's accounts and its registry of models, on the generated client.
import { AiApi, type AccountInput, type ModelInput, type UsageRequest } from "@kam/api"
import { mutationOptions, queryOptions } from "@tanstack/react-query"
import { configuration, slow } from "../client"
import { pilotSettingsKeys } from "./pilot"

export const aiApi = /* @__PURE__ */ new AiApi(configuration)

// Under Pilot's settings, because what an account may use changes what Pilot's tasks can use.
export const aiKeys = {
    all: [...pilotSettingsKeys.all, "ai"] as const,
    models: (kind: string) => [...aiKeys.all, "models", kind] as const,
    accounts: (kind: string) => [...aiKeys.all, "accounts", kind] as const,
    usage: (filter: UsageRequest) => [...aiKeys.all, "usage", filter] as const,
}

/** What the calls to the providers used and cost, narrowed by each filter that is set. */
export const usageOptions = (filter: UsageRequest) =>
    queryOptions({
        queryKey: aiKeys.usage(filter),
        queryFn: ({ signal }) => aiApi.usage(filter, { signal }),
    })

export const listModelsOptions = (kind: string) =>
    queryOptions({
        queryKey: aiKeys.models(kind),
        queryFn: async ({ signal }) => (await aiApi.listModels({ kind }, { signal })).items,
    })

export const addModelOptions = (kind: string) =>
    mutationOptions({ mutationFn: (body: ModelInput) => aiApi.addModel({ kind, body }) })

export const changeModelOptions = (kind: string) =>
    mutationOptions({
        mutationFn: ({ model, body }: { model: string; body: ModelInput }) =>
            aiApi.changeModel({ kind, model, body }),
    })

export const removeModelOptions = (kind: string) =>
    mutationOptions({ mutationFn: (model: string) => aiApi.removeModel({ kind, model }) })

export const loadDefaultModelsOptions = (kind: string) =>
    mutationOptions({ mutationFn: () => aiApi.loadDefaultModels({ kind }) })

export const listAccountsOptions = (kind: string) =>
    queryOptions({
        queryKey: aiKeys.accounts(kind),
        queryFn: async ({ signal }) => (await aiApi.listAccounts({ kind }, { signal })).items,
    })

// Adding or changing an account checks its key with the provider, which can take a while.
export const addAccountOptions = (kind: string) =>
    mutationOptions({
        mutationFn: (body: AccountInput) => aiApi.addAccount({ kind, body }, slow()),
    })

export const changeAccountOptions = (kind: string) =>
    mutationOptions({
        mutationFn: ({ account, body }: { account: string; body: AccountInput }) =>
            aiApi.changeAccount({ kind, account, body }, slow()),
    })

export const checkAccountOptions = (kind: string) =>
    mutationOptions({
        mutationFn: (account: string) => aiApi.checkAccount({ kind, account }, slow()),
    })

export const removeAccountOptions = (kind: string) =>
    mutationOptions({ mutationFn: (account: string) => aiApi.removeAccount({ kind, account }) })

export const orderAccountsOptions = (kind: string) =>
    mutationOptions({
        mutationFn: (accounts: string[]) => aiApi.orderAccounts({ kind, body: { accounts } }),
    })
