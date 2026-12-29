// Pilot's query keys on their own, so a page that only reads them again does not load Pilot's client.
export const pilotKeys = {
    status: (workspace: string) => ["ai", workspace] as const,
    chats: (workspace: string) => ["pilot-chats", workspace] as const,
    pageChats: (workspace: string, page: string) =>
        [...pilotKeys.chats(workspace), "page", page] as const,
    chat: (workspace: string, chat: string) => ["pilot-chat", workspace, chat],
    everyChat: () => ["pilot-chat"] as const,
    chatList: (
        workspace: string,
        filter: { archived?: boolean; sessions?: boolean; place?: string; attention?: boolean },
        q = "",
    ) =>
        [
            ...pilotKeys.chats(workspace),
            filter.archived ?? false,
            filter.sessions ?? false,
            filter.place ?? "",
            filter.attention ?? false,
            q,
        ] as const,
    subs: (workspace: string, chat: string) => ["pilot-subs", workspace, chat] as const,
    actions: (workspace: string, chat: string) => ["pilot-actions", workspace, chat] as const,
    repositories: (projects: string[] | null) =>
        ["pilot-repositories", ...(projects ?? ["*"])] as const,
    people: (workspace: string) => ["pilot-people", workspace] as const,
    itemSummary: (workspace: string, project: string, item: string) =>
        ["ai-summary", workspace, project, item] as const,
    projectSummary: (workspace: string, project: string) =>
        ["ai-summary", workspace, project] as const,
}
