// Pilot: its chats, suggestions, summaries and status, on the generated client (ATL-225). Pilot's calls are slow.
import {
    PilotApi,
    type ChangeChatInput,
    type DecideSuggestionsInput,
    type EditSuggestionInput,
    type ItemSummaryAnswer,
    type NewChatInput,
    type NoItemSummary,
    type RateAnswerInput,
    type SetAIProjectInput,
} from "@kam/api"
import { infiniteQueryOptions, mutationOptions, queryOptions } from "@tanstack/react-query"
import { configuration, slow } from "../client"
import { pilotKeys } from "./pilotKeys"

export const pilotApi = /* @__PURE__ */ new PilotApi(configuration)

export { pilotKeys }

/** Which projects Pilot may read, and what it may do there. */
export const aIStatusOptions = (workspace: string) =>
    queryOptions({
        queryKey: pilotKeys.status(workspace),
        queryFn: ({ signal }) => pilotApi.aIStatus(slow(signal)),
    })

/** The person's chats with Pilot, or those that wrote text for one wiki page. */
export const listChatsOptions = (workspace: string, page?: string) =>
    queryOptions({
        queryKey: page ? pilotKeys.pageChats(workspace, page) : pilotKeys.chats(workspace),
        queryFn: async ({ signal }) => (await pilotApi.listChats({ page }, { signal })).items,
    })

export const showChatOptions = (workspace: string, chat: string) =>
    queryOptions({
        queryKey: pilotKeys.chat(workspace, chat),
        queryFn: ({ signal }) => pilotApi.showChat({ chat }, slow(signal)),
    })

export const newChat = (body: NewChatInput) => pilotApi.newChat({ body }, slow())

export const changeChat = (chat: string, body: ChangeChatInput) =>
    pilotApi.changeChat({ chat, body }, slow())

export const stopResearch = (chat: string) => pilotApi.stopResearch({ chat }, slow())

export const removeChat = (chat: string) => pilotApi.removeChat({ chat }, slow())

export const rateAnswerOptions = () =>
    mutationOptions({
        mutationFn: ({
            chat,
            message,
            body,
        }: {
            chat: string
            message: number
            body: RateAnswerInput
        }) => pilotApi.rateAnswer({ chat, message: String(message), body }, slow()),
    })

export const listSuggestionsOptions = (workspace: string, chat: string) =>
    queryOptions({
        queryKey: pilotKeys.suggestions(workspace, chat),
        queryFn: async ({ signal }) => (await pilotApi.listSuggestions({ chat }, { signal })).items,
    })

export const decideSuggestionsOptions = () =>
    mutationOptions({
        mutationFn: ({ chat, body }: { chat: string; body: DecideSuggestionsInput }) =>
            pilotApi.decideSuggestions({ chat, body }, slow()),
    })

export const editSuggestionOptions = () =>
    mutationOptions({
        mutationFn: ({
            chat,
            suggestion,
            body,
        }: {
            chat: string
            suggestion: string
            body: EditSuggestionInput
        }) => pilotApi.editSuggestion({ chat, suggestion, body }, slow()),
    })

/** The repositories Pilot may read for the projects, or for all the person's projects (null). */
export const repositoriesOptions = (projects: string[] | null) =>
    queryOptions({
        queryKey: pilotKeys.repositories(projects),
        queryFn: ({ signal }) =>
            pilotApi.repositories(
                { project: projects?.length ? projects : undefined },
                slow(signal),
            ),
    })

/** The people Pilot may be pointed to with @. */
export const peopleOptions = (workspace: string) =>
    queryOptions({
        queryKey: pilotKeys.people(workspace),
        queryFn: async ({ signal }) => (await pilotApi.people({ signal })).items,
    })

/** The summary of an item, or none yet. */
type ItemSummary =
    | ItemSummaryAnswer
    | (NoItemSummary & { createdAt?: undefined; changed?: undefined })

export const itemSummaryOptions = (workspace: string, key: string, item: string, version: string) =>
    queryOptions({
        queryKey: [...pilotKeys.itemSummary(workspace, key, item), version],
        queryFn: async ({ signal }): Promise<ItemSummary> =>
            pilotApi.itemSummary({ key, item }, slow(signal)),
    })

export const refreshItemSummaryOptions = (key: string, item: string) =>
    mutationOptions({
        mutationFn: async (again: boolean): Promise<ItemSummary> =>
            pilotApi.refreshItemSummary({ key, item, body: { again } }, slow()),
    })

export const projectSummaryOptions = (key: string) =>
    mutationOptions({ mutationFn: () => pilotApi.projectSummary({ key }, slow()) })

export const setAIProjectOptions = (key: string) =>
    mutationOptions({
        mutationFn: (body: SetAIProjectInput) => pilotApi.setAIProject({ key, body }, slow()),
    })

// Pilot's settings: the workspace's settings, instructions, numbers, AI providers and other services (the settings
// pages). Their keys stay those that the pages invalidate: ["ai-settings", ...] and ["connections", ...].
import type {
    AllowConnectionToolInput,
    ConnectionInput,
    KeepConnectionToolInput,
    OrderAIProvidersInput,
    ProviderInput,
    SaveAISettingsInput,
    SaveInstructionsInput,
    StartConnectionInput,
} from "@kam/api"

export const pilotSettingsKeys = {
    all: ["ai-settings"] as const,
    basics: () => [...pilotSettingsKeys.all, "basics"] as const,
    instructions: () => [...pilotSettingsKeys.all, "instructions"] as const,
    numbers: (days: number) => [...pilotSettingsKeys.all, "numbers", days] as const,
    numbersByPerson: (days: number) =>
        [...pilotSettingsKeys.all, "numbers", "people", days] as const,
    providers: () => [...pilotSettingsKeys.all, "providers"] as const,
    connections: ["connections"] as const,
    adminConnections: () => [...pilotSettingsKeys.connections, "admin"] as const,
    ownConnections: () => [...pilotSettingsKeys.connections, "own"] as const,
    toolCalls: () => [...pilotSettingsKeys.connections, "calls"] as const,
}

export const aISettingsOptions = () =>
    queryOptions({
        queryKey: pilotSettingsKeys.basics(),
        queryFn: ({ signal }) => pilotApi.aISettings(slow(signal)),
    })

export const saveAISettingsOptions = () =>
    mutationOptions({
        mutationFn: (body: SaveAISettingsInput) => pilotApi.saveAISettings({ body }, slow()),
    })

export const instructionsOptions = () =>
    queryOptions({
        queryKey: pilotSettingsKeys.instructions(),
        queryFn: ({ signal }) => pilotApi.instructions(slow(signal)),
    })

export const saveInstructionsOptions = () =>
    mutationOptions({
        mutationFn: (body: SaveInstructionsInput) => pilotApi.saveInstructions({ body }, slow()),
    })

export const numbersOptions = (days: number) =>
    queryOptions({
        queryKey: pilotSettingsKeys.numbers(days),
        queryFn: ({ signal }) => pilotApi.numbers({ days }, slow(signal)),
    })

export const numbersByPersonOptions = (days: number) =>
    queryOptions({
        queryKey: pilotSettingsKeys.numbersByPerson(days),
        queryFn: async ({ signal }) =>
            (await pilotApi.numbersByPerson({ days }, slow(signal))).items,
    })

export const forgetUnclearOptions = () =>
    mutationOptions({ mutationFn: () => pilotApi.forgetUnclear(slow()) })

export const listAIProvidersOptions = () =>
    queryOptions({
        queryKey: pilotSettingsKeys.providers(),
        queryFn: async ({ signal }) => (await pilotApi.listAIProviders(slow(signal))).items,
    })

export const orderAIProvidersOptions = () =>
    mutationOptions({
        mutationFn: (body: OrderAIProvidersInput) => pilotApi.orderAIProviders({ body }, slow()),
    })

export const saveAIProviderOptions = (kind: string) =>
    mutationOptions({
        mutationFn: (body: ProviderInput) => pilotApi.saveAIProvider({ kind, body }, slow()),
    })

/** The models that the provider offers for the key. */
export const aIProviderModelsOptions = (kind: string) =>
    mutationOptions({
        mutationFn: async (body: ProviderInput) =>
            (await pilotApi.aIProviderModels({ kind, body }, slow())).items,
    })

export const checkAIProviderOptions = (kind: string) =>
    mutationOptions({ mutationFn: () => pilotApi.checkAIProvider({ kind, body: {} }, slow()) })

export const removeAIProviderOptions = (kind: string) =>
    mutationOptions({ mutationFn: () => pilotApi.removeAIProvider({ kind }, slow()) })

/** The other services that Pilot may use, as an admin sets them up. */
export const connectionsOptions = () =>
    queryOptions({
        queryKey: pilotSettingsKeys.adminConnections(),
        queryFn: ({ signal }) => pilotApi.connections(slow(signal)),
    })

/** The services where the signed-in person signs in personally. */
export const ownConnectionsOptions = () =>
    queryOptions({
        queryKey: pilotSettingsKeys.ownConnections(),
        queryFn: async ({ signal }) => (await pilotApi.ownConnections(slow(signal))).items,
    })

export const addConnectionOptions = () =>
    mutationOptions({
        mutationFn: (body: ConnectionInput) => pilotApi.addConnection({ body }, slow()),
    })

export const changeConnectionOptions = (connection: string) =>
    mutationOptions({
        mutationFn: (body: ConnectionInput) =>
            pilotApi.changeConnection({ connection, body }, slow()),
    })

export const allowConnectionToolOptions = (connection: string) =>
    mutationOptions({
        mutationFn: (body: AllowConnectionToolInput) =>
            pilotApi.allowConnectionTool({ connection, body }, slow()),
    })

/** Keeps one tool of a service to some roles. No roles is everyone who may use the service. */
export const keepConnectionToolOptions = (connection: string) =>
    mutationOptions({
        mutationFn: (body: KeepConnectionToolInput) =>
            pilotApi.keepConnectionTool({ connection, body }, slow()),
    })

/** What Pilot called at other services, and what it was refused, newest first, a page at a time. */
export const toolCallsOptions = () =>
    infiniteQueryOptions({
        queryKey: pilotSettingsKeys.toolCalls(),
        queryFn: ({ pageParam, signal }) =>
            pilotApi.toolCalls({ cursor: pageParam || undefined }, slow(signal)),
        initialPageParam: "",
        getNextPageParam: (page) => page.next || undefined,
    })

export const loadConnectionOptions = (connection: string) =>
    mutationOptions({ mutationFn: () => pilotApi.loadConnection({ connection }, slow()) })

export const removeConnectionOptions = (connection: string) =>
    mutationOptions({ mutationFn: () => pilotApi.removeConnection({ connection }, slow()) })

/** Signs the person in at a service, or saves their own key there. A sign-in answers the address to go to. */
export const startConnectionOptions = () =>
    mutationOptions({
        mutationFn: ({ connection, body }: { connection: string; body: StartConnectionInput }) =>
            pilotApi.startConnection({ connection, body }, slow()),
    })

export const leaveConnectionOptions = () =>
    mutationOptions({
        mutationFn: (connection: string) => pilotApi.leaveConnection({ connection }, slow()),
    })
