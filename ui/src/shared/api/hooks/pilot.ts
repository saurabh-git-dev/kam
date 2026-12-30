// Pilot: its chats, suggestions, summaries and status, on the generated client. Pilot's calls are slow.
import {
    PilotApi,
    type ChangeSessionInput,
    type DecideActionsInput,
    type EditActionInput,
    type NewSessionInput,
    type RateAnswerInput,
    type SetProjectSettingsInput,
} from "@kam/api"
import { infiniteQueryOptions, mutationOptions, queryOptions } from "@tanstack/react-query"
import { configuration, slow } from "../client"
import { pilotKeys } from "./pilotKeys"

export const pilotApi = /* @__PURE__ */ new PilotApi(configuration)

export { pilotKeys }

export const aIStatusOptions = (workspace: string) =>
    queryOptions({
        queryKey: pilotKeys.status(workspace),
        queryFn: ({ signal }) => pilotApi.status(slow(signal)),
    })

/** The person's chats with Pilot, or those that wrote text for one wiki page. Without a filter, the unarchived ones. */
export const listChatsOptions = (
    workspace: string,
    page?: string,
    filter: ChatFilter = {},
    q?: string,
) =>
    queryOptions({
        queryKey: page
            ? pilotKeys.pageChats(workspace, page)
            : pilotKeys.chatList(workspace, filter, q),
        queryFn: async ({ signal }) =>
            (await pilotApi.listSessions({ page, ...filter, ...(q ? { q } : {}) }, { signal }))
                .items,
    })

/** How many chats one read of the list holds at most. A list this long may have more, so its search asks kam. */
export const chatListLimit = 200

/** Whether the person has archived chats to show. */
export const chatFiltersOptions = (workspace: string) =>
    queryOptions({
        queryKey: [...pilotKeys.chats(workspace), "filters"],
        queryFn: ({ signal }) => pilotApi.sessionFilters({ signal }),
    })

/** Whether any of the person's chats is working or has an answer they have not seen. */
export const sessionStatusOptions = (workspace: string) =>
    queryOptions({
        queryKey: [...pilotKeys.chats(workspace), "status"],
        queryFn: ({ signal }) => pilotApi.sessionStatus({ signal }),
    })

/** Pilot Chat in use, its archived chats, or Pilot Sessions: the sessions of every other place. */
export type ChatFilter = {
    archived?: boolean
    sessions?: boolean
    /** Only the sessions of one place, by its kind. */
    place?: string
    /** Only what ended badly, or has a sub session that did. */
    attention?: boolean
}

export const showChatOptions = (workspace: string, chat: string) =>
    queryOptions({
        queryKey: pilotKeys.chat(workspace, chat),
        queryFn: ({ signal }) => pilotApi.showSession({ session: chat }, slow(signal)),
    })

export const newChat = (body: NewSessionInput) => pilotApi.newSession({ body }, slow())

export const changeChat = (chat: string, body: ChangeSessionInput) =>
    pilotApi.changeSession({ session: chat, body }, slow())

/** Keeps a message written while Pilot answers in the chat. The next answer takes every message that waits. */
export const waitChat = (chat: string, text: string) =>
    pilotApi.waitSession({ session: chat, body: { text } }, slow())

/** Ends the answer the chat is writing, also one that went on after its page closed. */
export const stopAnswer = (chat: string) => pilotApi.stopAnswer({ session: chat }, slow())

/** Summarises the chat so far into one message, which models read in place of what it covers. */
export const compactChat = (chat: string) => pilotApi.compactSession({ session: chat }, slow())

export const removeChat = (chat: string) => pilotApi.removeSession({ session: chat }, slow())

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
        }) => pilotApi.rateAnswer({ session: chat, message: String(message), body }, slow()),
    })

export const listActionsOptions = (workspace: string, chat: string) =>
    queryOptions({
        queryKey: pilotKeys.actions(workspace, chat),
        queryFn: async ({ signal }) =>
            (await pilotApi.listActions({ session: chat }, { signal })).items,
    })

export const decideActionsOptions = () =>
    mutationOptions({
        mutationFn: ({ chat, body }: { chat: string; body: DecideActionsInput }) =>
            pilotApi.decideActions({ session: chat, body }, slow()),
    })

export const editActionOptions = () =>
    mutationOptions({
        mutationFn: ({
            chat,
            action,
            body,
        }: {
            chat: string
            action: string
            body: EditActionInput
        }) => pilotApi.editAction({ session: chat, action, body }, slow()),
    })

export const repositoriesOptions = (projects: string[] | null) =>
    queryOptions({
        queryKey: pilotKeys.repositories(projects),
        queryFn: ({ signal }) =>
            pilotApi.repositories(
                { project: projects?.length ? projects : undefined },
                slow(signal),
            ),
    })

export const peopleOptions = (workspace: string) =>
    queryOptions({
        queryKey: pilotKeys.people(workspace),
        queryFn: async ({ signal }) => (await pilotApi.people({ signal })).items,
    })

export const setAIProjectOptions = (key: string) =>
    mutationOptions({
        mutationFn: (body: SetProjectSettingsInput) =>
            pilotApi.setProjectSettings({ key, body }, slow()),
    })

// Pilot's settings: the workspace's settings, instructions, numbers, the models of its tasks and other services (the settings
// pages). Their keys stay those that the pages invalidate: ["ai-settings", ...] and ["connections", ...].
import type {
    AllowConnectionToolInput,
    NumbersRequest,
    ConnectionInput,
    SetConnectionToolRolesInput,
    SaveSettingsInput,
    SaveInstructionsInput,
    SaveTaskModelsInput,
    StartConnectionInput,
} from "@kam/api"

export const pilotSettingsKeys = {
    all: ["ai-settings"] as const,
    basics: () => [...pilotSettingsKeys.all, "basics"] as const,
    instructions: () => [...pilotSettingsKeys.all, "instructions"] as const,
    numbers: (filter: NumbersRequest) => [...pilotSettingsKeys.all, "numbers", filter] as const,
    numbersByPerson: (filter: NumbersRequest) =>
        [...pilotSettingsKeys.all, "numbers", "people", filter] as const,
    taskModels: () => [...pilotSettingsKeys.all, "task-models"] as const,
    rules: () => [...pilotSettingsKeys.all, "rules"] as const,
    connections: ["connections"] as const,
    adminConnections: () => [...pilotSettingsKeys.connections, "admin"] as const,
    ownConnections: () => [...pilotSettingsKeys.connections, "own"] as const,
    toolCalls: () => [...pilotSettingsKeys.connections, "calls"] as const,
}

export const aISettingsOptions = () =>
    queryOptions({
        queryKey: pilotSettingsKeys.basics(),
        queryFn: ({ signal }) => pilotApi.settings(slow(signal)),
    })

export const saveAISettingsOptions = () =>
    mutationOptions({
        mutationFn: (body: SaveSettingsInput) => pilotApi.saveSettings({ body }, slow()),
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

/** Pilot's usage: the requests of the last so many days, narrowed by each filter that is set. */
export const numbersOptions = (filter: NumbersRequest) =>
    queryOptions({
        queryKey: pilotSettingsKeys.numbers(filter),
        queryFn: ({ signal }) => pilotApi.numbers(filter, slow(signal)),
    })

export const numbersByPersonOptions = (filter: NumbersRequest) =>
    queryOptions({
        queryKey: pilotSettingsKeys.numbersByPerson(filter),
        queryFn: async ({ signal }) => (await pilotApi.numbersByPerson(filter, slow(signal))).items,
    })

export const taskModelsOptions = () =>
    queryOptions({
        queryKey: pilotSettingsKeys.taskModels(),
        queryFn: ({ signal }) => pilotApi.taskModels({ signal }),
    })

export const saveTaskModelsOptions = (task: string) =>
    mutationOptions({
        mutationFn: (body: SaveTaskModelsInput) => pilotApi.saveTaskModels({ task, body }),
    })

export const connectionsOptions = () =>
    queryOptions({
        queryKey: pilotSettingsKeys.adminConnections(),
        queryFn: ({ signal }) => pilotApi.connections(slow(signal)),
    })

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
export const setConnectionToolRolesOptions = (connection: string) =>
    mutationOptions({
        mutationFn: (body: SetConnectionToolRolesInput) =>
            pilotApi.setConnectionToolRoles({ connection, body }, slow()),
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
