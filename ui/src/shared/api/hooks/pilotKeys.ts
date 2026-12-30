// Pilot's query keys on their own, so a page that only reads them again does not load Pilot's client.
export const pilotKeys = {
    status: (workspace: string) => ["pilot", workspace] as const,
    sessions: (workspace: string) => ["pilot-sessions", workspace] as const,
    pageSessions: (workspace: string, page: string) =>
        [...pilotKeys.sessions(workspace), "page", page] as const,
    session: (workspace: string, session: string) => ["pilot-session", workspace, session],
    everySession: () => ["pilot-session"] as const,
    sessionList: (
        workspace: string,
        filter: { archived?: boolean; sessions?: boolean; place?: string; attention?: boolean },
        q = "",
    ) =>
        [
            ...pilotKeys.sessions(workspace),
            filter.archived ?? false,
            filter.sessions ?? false,
            filter.place ?? "",
            filter.attention ?? false,
            q,
        ] as const,
    subs: (workspace: string, session: string) => ["pilot-subs", workspace, session] as const,
    actions: (workspace: string, session: string) => ["pilot-actions", workspace, session] as const,
    repositories: (projects: string[] | null) =>
        ["pilot-repositories", ...(projects ?? ["*"])] as const,
    mentionablePeople: (workspace: string) => ["pilot-mentionable-people", workspace] as const,
    itemSummary: (workspace: string, project: string, item: string) =>
        ["pilot-summary", workspace, project, item] as const,
    projectSummary: (workspace: string, project: string) =>
        ["pilot-summary", workspace, project] as const,
}
