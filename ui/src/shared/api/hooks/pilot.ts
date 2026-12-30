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

export const pilotStatusOptions = (workspace: string) =>
    queryOptions({
        queryKey: pilotKeys.status(workspace),
        queryFn: ({ signal }) => pilotApi.status(slow(signal)),
    })

/** The person's chats with Pilot, or those that wrote text for one wiki page. Without a filter, the unarchived ones. */
export const listSessionsOptions = (
    workspace: string,
    page?: string,
    filter: SessionFilter = {},
    q?: string,
) =>
    queryOptions({
        queryKey: page
            ? pilotKeys.pageSessions(workspace, page)
            : pilotKeys.sessionList(workspace, filter, q),
        queryFn: async ({ signal }) =>
            (await pilotApi.listSessions({ page, ...filter, ...(q ? { q } : {}) }, { signal }))
                .items,
    })

/** How many chats one read of the list holds at most. A list this long may have more, so its search asks kam. */
export const sessionListLimit = 200

/** Whether the person has archived chats to show. */
export const sessionFiltersOptions = (workspace: string) =>
    queryOptions({
        queryKey: [...pilotKeys.sessions(workspace), "filters"],
        queryFn: ({ signal }) => pilotApi.sessionFilters({ signal }),
    })

/** Whether any of the person's chats is working or has an answer they have not seen. */
export const sessionStatusOptions = (workspace: string) =>
    queryOptions({
        queryKey: [...pilotKeys.sessions(workspace), "status"],
        queryFn: ({ signal }) => pilotApi.sessionStatus({ signal }),
    })

/** Pilot Chat in use, its archived chats, or Pilot Sessions: the sessions of every other place. */
export type SessionFilter = {
    archived?: boolean
    sessions?: boolean
    /** Only the sessions of one surface. */
    surface?: string
    /** Only what ended badly, or has a sub session that did. */
    attention?: boolean
}

export const showSessionOptions = (workspace: string, session: string) =>
    queryOptions({
        queryKey: pilotKeys.session(workspace, session),
        queryFn: ({ signal }) => pilotApi.showSession({ session }, slow(signal)),
    })

export const newSession = (body: NewSessionInput) => pilotApi.newSession({ body }, slow())

export const changeSession = (session: string, body: ChangeSessionInput) =>
    pilotApi.changeSession({ session, body }, slow())

/** Keeps a message written while Pilot answers in the chat. The next answer takes every message that waits. */
export const waitSession = (session: string, text: string) =>
    pilotApi.waitSession({ session, body: { text } }, slow())

/** Ends the answer the chat is writing, also one that went on after its page closed. */
export const stopAnswer = (session: string) => pilotApi.stopAnswer({ session }, slow())

/** Summarises the chat so far into one message, which models read in place of what it covers. */
export const compactSession = (session: string) => pilotApi.compactSession({ session }, slow())

export const removeSession = (session: string) => pilotApi.removeSession({ session }, slow())

export const rateAnswerOptions = () =>
    mutationOptions({
        mutationFn: ({
            session,
            message,
            body,
        }: {
            session: string
            message: number
            body: RateAnswerInput
        }) => pilotApi.rateAnswer({ session, message: String(message), body }, slow()),
    })

export const listActionsOptions = (workspace: string, session: string) =>
    queryOptions({
        queryKey: pilotKeys.actions(workspace, session),
        queryFn: async ({ signal }) => (await pilotApi.listActions({ session }, { signal })).items,
    })

export const decideActionsOptions = () =>
    mutationOptions({
        mutationFn: ({ session, body }: { session: string; body: DecideActionsInput }) =>
            pilotApi.decideActions({ session, body }, slow()),
    })

export const editActionOptions = () =>
    mutationOptions({
        mutationFn: ({
            session,
            action,
            body,
        }: {
            session: string
            action: string
            body: EditActionInput
        }) => pilotApi.editAction({ session, action, body }, slow()),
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

export const mentionablePeopleOptions = (workspace: string) =>
    queryOptions({
        queryKey: pilotKeys.mentionablePeople(workspace),
        queryFn: async ({ signal }) => (await pilotApi.mentionablePeople({ signal })).items,
    })

export const setProjectPilotOptions = (key: string) =>
    mutationOptions({
        mutationFn: (body: SetProjectSettingsInput) =>
            pilotApi.setProjectSettings({ key, body }, slow()),
    })

// Pilot's settings: the workspace's settings, instructions, usage, the models of its tasks and other services (the settings
// pages). Their keys stay those that the pages invalidate: ["pilot-settings", ...] and ["connections", ...].
import type {
    AllowConnectionToolInput,
    PilotUsageRequest,
    ConnectionInput,
    SetConnectionToolRolesInput,
    SaveSettingsInput,
    SaveInstructionsInput,
    SaveTaskModelsInput,
    StartConnectionInput,
} from "@kam/api"

export const pilotSettingsKeys = {
    all: ["pilot-settings"] as const,
    basics: () => [...pilotSettingsKeys.all, "basics"] as const,
    instructions: () => [...pilotSettingsKeys.all, "instructions"] as const,
    usage: (filter: PilotUsageRequest) => [...pilotSettingsKeys.all, "usage", filter] as const,
    usageByPerson: (filter: PilotUsageRequest) =>
        [...pilotSettingsKeys.all, "usage", "people", filter] as const,
    taskModels: () => [...pilotSettingsKeys.all, "task-models"] as const,
    rules: () => [...pilotSettingsKeys.all, "rules"] as const,
    connections: ["connections"] as const,
    adminConnections: () => [...pilotSettingsKeys.connections, "admin"] as const,
    ownConnections: () => [...pilotSettingsKeys.connections, "own"] as const,
    toolCalls: () => [...pilotSettingsKeys.connections, "calls"] as const,
}

export const pilotSettingsOptions = () =>
    queryOptions({
        queryKey: pilotSettingsKeys.basics(),
        queryFn: ({ signal }) => pilotApi.settings(slow(signal)),
    })

export const savePilotSettingsOptions = () =>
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
export const pilotUsageOptions = (filter: PilotUsageRequest) =>
    queryOptions({
        queryKey: pilotSettingsKeys.usage(filter),
        queryFn: ({ signal }) => pilotApi.pilotUsage(filter, slow(signal)),
    })

export const pilotUsageByPersonOptions = (filter: PilotUsageRequest) =>
    queryOptions({
        queryKey: pilotSettingsKeys.usageByPerson(filter),
        queryFn: async ({ signal }) =>
            (await pilotApi.pilotUsageByPerson(filter, slow(signal))).items,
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

export const signOutConnectionOptions = () =>
    mutationOptions({
        mutationFn: (connection: string) => pilotApi.leaveConnection({ connection }, slow()),
    })
