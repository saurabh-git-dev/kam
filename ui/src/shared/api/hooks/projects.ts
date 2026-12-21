// Projects, on the generated client (ATL-225).
import {
    ProjectsApi,
    type BoardRequest,
    type ConfirmImportInput,
    type CreateProjectInput,
    type SeeChangesInput,
    type SetBlockedRuleInput,
} from "@kam/api"
import { mutationOptions, queryOptions } from "@tanstack/react-query"
import { Refused } from "../../lib/request"
import { configuration } from "../client"

export const projectsApi = /* @__PURE__ */ new ProjectsApi(configuration)

export const projectKeys = {
    all: ["projects"] as const,
    list: () => [...projectKeys.all, "list"] as const,
    /** The projects as the workspace's pages read them. */
    workspace: (workspace: string) => [...projectKeys.all, workspace] as const,
    members: (workspace: string, key: string) => ["members", workspace, key] as const,
    /** Without a key: the imports of every project. */
    imports: (key?: string) => (key ? (["imports", key] as const) : (["imports"] as const)),
    /** Everything of one project's board starts with this: the board itself, its usage, previews. */
    board: (workspace: string, key: string, ...rest: (string | number)[]) =>
        ["board", workspace, key, ...rest] as const,
    /** The unread inbox entries of every board, and how many each project has. */
    unread: (workspace: string) => ["unread-changes", workspace] as const,
    changes: (workspace: string, key: string) => ["unread-changes", workspace, key] as const,
    recent: (workspace: string, key: string, after?: number) =>
        ["recent-changes", workspace, key, after] as const,
    // Under the same start as changes, so reading them anywhere refreshes the counts too.
    changeCounts: (workspace: string) => ["unread-changes", workspace, "/counts"] as const,
}

/** The projects the signed-in person can open. With a workspace, under the key the workspace's pages use. */
export const listProjectsOptions = (workspace?: string) =>
    queryOptions({
        queryKey: workspace === undefined ? projectKeys.list() : projectKeys.workspace(workspace),
        queryFn: async ({ signal }) => (await projectsApi.listProjects({ signal })).items,
    })

export const createProjectOptions = () =>
    mutationOptions({
        mutationFn: (body: CreateProjectInput) => projectsApi.createProject({ body }),
    })

export const renameOptions = (key: string) =>
    mutationOptions({
        mutationFn: (body: { name: string; description: string }) =>
            projectsApi.rename({ key, body }),
    })

export const archiveOptions = (key: string) =>
    mutationOptions({
        mutationFn: (archived: boolean) => projectsApi.archive({ key, body: { archived } }),
    })

/** Deletes a project; name is what the person typed to confirm it. */
export const deleteProjectOptions = (key: string) =>
    mutationOptions({
        mutationFn: (name: string) => projectsApi.deleteProject({ key, body: { name } }),
    })

export const membersOptions = (workspace: string, key: string) =>
    queryOptions({
        queryKey: projectKeys.members(workspace, key),
        queryFn: ({ signal }) => projectsApi.members({ key }, { signal }),
    })

export const setMemberOptions = (key: string) =>
    mutationOptions({
        mutationFn: (body: { email: string; role?: string }) =>
            projectsApi.setMember({ key, body }),
    })

export const removeMemberOptions = (key: string) =>
    mutationOptions({
        mutationFn: (email: string) => projectsApi.removeMember({ key, body: { email } }),
    })

export const listImportsOptions = (key: string) =>
    queryOptions({
        queryKey: projectKeys.imports(key),
        queryFn: ({ signal }) => projectsApi.listImports({ key }, { signal }),
    })

export const stopImportOptions = (key: string) =>
    mutationOptions({ mutationFn: (id: string) => projectsApi.stopImport({ key, id }) })

export const confirmImportOptions = (key: string) =>
    mutationOptions({
        mutationFn: ({ id, body }: { id: string; body: ConfirmImportInput }) =>
            projectsApi.confirmImport({ key, id, body }),
    })

/**
 * A project's board, for a query of the board's own (boardQuery). The server answers 404 both for a project that
 * doesn't exist and for one the person isn't in: that is the error "unreachable", which the board doesn't retry.
 */
export const boardOptions = (workspace: string, key: string, query: string) =>
    queryOptions({
        queryKey: projectKeys.board(workspace, key, query),
        queryFn: ({ signal }) =>
            projectsApi
                .board(
                    {
                        key,
                        ...(Object.fromEntries(new URLSearchParams(query)) as Omit<
                            BoardRequest,
                            "key"
                        >),
                    },
                    { signal },
                )
                .catch((problem: unknown) => {
                    throw problem instanceof Refused && problem.status === 404
                        ? new Error("unreachable")
                        : problem
                }),
    })

/** The board with how many items have each status and label, for the workflow settings. */
export const boardUsageOptions = (workspace: string, key: string) =>
    queryOptions({
        queryKey: projectKeys.board(workspace, key, "usage"),
        queryFn: ({ signal }) => projectsApi.board({ key, usage: "1" }, { signal }),
    })

/** The board as far as one item needs it, for a preview of a link to that item. A preview waits 10 s. */
export const boardPreviewOptions = (workspace: string, key: string, item: string) =>
    queryOptions({
        queryKey: projectKeys.board(workspace, key, "preview", item),
        queryFn: ({ signal }) =>
            projectsApi.board(
                { key, item },
                { signal: AbortSignal.any([signal, AbortSignal.timeout(10_000)]) },
            ),
    })

export const setBlockedRuleOptions = (key: string) =>
    mutationOptions({
        mutationFn: (rule: SetBlockedRuleInput["rule"]) =>
            projectsApi.setBlockedRule({ key, body: { rule } }),
    })

/** The person's unread inbox entries about a project, newest first. */
export const projectChangesOptions = (workspace: string, key: string) =>
    queryOptions({
        queryKey: projectKeys.changes(workspace, key),
        queryFn: async ({ signal }) =>
            (await projectsApi.projectChanges({ key }, { signal })).changes ?? [],
    })

/** What others changed after a change the board knows, notified or not. Without one, only the newest there is. */
export const recentChangesOptions = (workspace: string, key: string, after?: number) =>
    queryOptions({
        queryKey: projectKeys.recent(workspace, key, after),
        queryFn: ({ signal }) =>
            projectsApi.recentChanges({ key, after: after?.toString() }, { signal }),
        gcTime: 0,
    })

/** Marks changes as read: opened with the item ("item"), or read one by one ("read"). */
export const seeChangesOptions = (key: string) =>
    mutationOptions({
        mutationFn: (body: SeeChangesInput) =>
            projectsApi.seeChanges({ key, body }).catch((problem: unknown) => {
                throw new Error("Could not mark the changes as read. They stay unread.", {
                    cause: problem,
                })
            }),
        retry: 2,
    })

/** How many unread inbox entries the person has, by project. Projects with none are left out. */
export const projectChangeCountsOptions = (workspace: string) =>
    queryOptions({
        queryKey: projectKeys.changeCounts(workspace),
        queryFn: async ({ signal }) =>
            new Map(
                ((await projectsApi.unreadCounts({ signal })).projects ?? []).map((row) => [
                    row.key,
                    row.unread,
                ]),
            ),
    })

/** Every icon statuses, labels and views can use, with its group and search words. The table changes with a release. */
export const iconsOptions = () =>
    queryOptions({
        queryKey: ["icons"] as const,
        queryFn: async ({ signal }) => (await projectsApi.icons({ signal })).icons,
        staleTime: Infinity,
    })
