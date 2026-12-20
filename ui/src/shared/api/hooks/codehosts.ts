// Code hosts: GitLab, Gitea and Forgejo connected with a token, GitHub connected with an app, and each person's own
// accounts there, on the generated client (ATL-225).
import {
    CodehostsApi,
    type AddCodeHostInput,
    type ProjectRepositoryInput,
    type RepositoryLinkingInput,
    type SaveGitHubIntegrationInput,
    type StartGitHubRegistrationInput,
} from "@kam/api"
import { mutationOptions, queryOptions } from "@tanstack/react-query"
import { configuration } from "../client"
import { Refused } from "../../lib/request"

export const codehostsApi = /* @__PURE__ */ new CodehostsApi(configuration)

export const codeHostKeys = {
    all: ["code-hosts"] as const,
    accounts: () => [...codeHostKeys.all, "accounts"] as const,
    list: () => [...codeHostKeys.all, "list"] as const,
    project: (key: string) => [...codeHostKeys.all, "project", key] as const,
    choices: (key: string, host: string) =>
        [...codeHostKeys.all, "project", key, "choices", host] as const,
    gitHub: (workspace: string) => ["workspace-integrations", workspace, "github"] as const,
    gitHubInstalled: (workspace: string, installation?: number | null) =>
        ["github-installed-repositories", workspace, installation] as const,
    gitHubAccount: (workspace: string) => ["github-account", workspace] as const,
    preview: (workspace: string, url: string) =>
        [...codeHostKeys.all, "preview", workspace, url] as const,
    /** The links of items to code hosts; a change of a host or an account reads them all again. */
    development: () => ["development"] as const,
    developmentOf: (url: string) => [...codeHostKeys.development(), url] as const,
}

/** The signed-in person's accounts at each code host. */
export const listCodeHostAccountsOptions = () =>
    queryOptions({
        queryKey: codeHostKeys.accounts(),
        queryFn: async ({ signal }) => (await codehostsApi.listCodeHostAccounts({ signal })).items,
    })

export const listCodeHostsOptions = () =>
    queryOptions({
        queryKey: codeHostKeys.list(),
        queryFn: async ({ signal }) => (await codehostsApi.listCodeHosts({ signal })).items,
    })

export const addCodeHostOptions = () =>
    mutationOptions({ mutationFn: (body: AddCodeHostInput) => codehostsApi.addCodeHost({ body }) })

export const renameCodeHostOptions = () =>
    mutationOptions({
        mutationFn: ({ host, name }: { host: string; name: string }) =>
            codehostsApi.renameCodeHost({ host, body: { name } }),
    })

export const removeCodeHostOptions = () =>
    mutationOptions({ mutationFn: (host: string) => codehostsApi.removeCodeHost({ host }) })

export const renewCodeHostTokenOptions = () =>
    mutationOptions({
        mutationFn: ({ host, token }: { host: string; token: string }) =>
            codehostsApi.renewCodeHostToken({ host, body: { token } }),
    })

export const removeCodeHostRepositoryOptions = () =>
    mutationOptions({
        mutationFn: ({ host, repositoryId }: { host: string; repositoryId: number }) =>
            codehostsApi.removeCodeHostRepository({ host, body: { repositoryId } }),
    })

export const linkCodeHostAccountOptions = () =>
    mutationOptions({
        mutationFn: ({ host, token }: { host: string; token: string }) =>
            codehostsApi.linkCodeHostAccount({ host, body: { token } }),
    })

export const unlinkCodeHostAccountOptions = () =>
    mutationOptions({ mutationFn: (host: string) => codehostsApi.unlinkCodeHostAccount({ host }) })

/** The GitHub App of the workspace, or null for someone who may not manage it. */
export const gitHubIntegrationOptions = (workspace: string) =>
    queryOptions({
        queryKey: codeHostKeys.gitHub(workspace),
        queryFn: async ({ signal }) => {
            try {
                return await codehostsApi.gitHubIntegration({ signal })
            } catch (error) {
                if (error instanceof Refused && error.status === 403) return null
                throw error
            }
        },
    })

/** The repositories that the GitHub App was installed on. */
export const gitHubInstallationRepositoriesOptions = (
    workspace: string,
    installation?: number | null,
) =>
    queryOptions({
        queryKey: codeHostKeys.gitHubInstalled(workspace, installation),
        queryFn: async ({ signal }) =>
            (await codehostsApi.gitHubInstallationRepositories({ signal })).items,
    })

export const saveGitHubIntegrationOptions = () =>
    mutationOptions({
        mutationFn: (body: SaveGitHubIntegrationInput) =>
            codehostsApi.saveGitHubIntegration({ body }),
    })

/** Where and what to send to GitHub to register the workspace's GitHub App. */
export const startGitHubRegistrationOptions = () =>
    mutationOptions({
        mutationFn: (body: StartGitHubRegistrationInput) =>
            codehostsApi.startGitHubRegistration({ body }),
    })

/** Whether the signed-in person's GitHub account is linked. */
export const gitHubAccountStatusOptions = (workspace: string) =>
    queryOptions({
        queryKey: codeHostKeys.gitHubAccount(workspace),
        queryFn: ({ signal }) => codehostsApi.gitHubAccountStatus({ signal }),
    })

/** Where to authorize on GitHub to link the person's account. */
/** From is where linking started, which GitHub comes back to (ATL-237). */
export const startGitHubAccountOptions = () =>
    mutationOptions({
        mutationFn: (from: "accounts" | "integration") =>
            codehostsApi.startGitHubAccount({ body: { from } }),
    })

export const unlinkGitHubAccountOptions = () =>
    mutationOptions({ mutationFn: () => codehostsApi.unlinkGitHubAccount() })

/**
 * The pull requests, branches and commits of one work item, at each code host. url is the item's address, which names
 * it in the key ("development", url) that the item's pages and the code host settings refresh.
 */
export const itemDevelopmentOptions = (url: string, at: { key: string; item: string }) =>
    queryOptions({
        queryKey: codeHostKeys.developmentOf(url),
        queryFn: ({ signal }) => codehostsApi.itemDevelopment(at, { signal }),
    })

/** The development links of every item on a project's board, by item. */
export const boardDevelopmentOptions = (workspace: string, key: string) =>
    queryOptions({
        queryKey: ["board", workspace, key, "development"] as const,
        queryFn: ({ signal }) => codehostsApi.boardDevelopment({ key }, { signal }),
    })

/** Switches "done when merged" of a work item on or off. */
export const completeWhenMergedOptions = (at: { key: string; item: string }) =>
    mutationOptions({
        mutationFn: (on: boolean) => codehostsApi.completeWhenMerged({ ...at, body: { on } }),
    })

/**
 * What a link to lines of code, an issue or a pull request shows to the signed-in person, read with their own account at
 * its host (ATL-227). It is asked for only when the link is shown or pointed at, and kept for a few minutes.
 */
export const previewCodeOptions = (workspace: string, url: string) =>
    queryOptions({
        queryKey: codeHostKeys.preview(workspace, url),
        queryFn: ({ signal }) => codehostsApi.previewCode({ body: { url } }, { signal }),
        staleTime: 5 * 60_000,
        retry: false,
    })

/** A project's repositories from every code host, and the hosts more can be added from (ATL-229). */
export const projectRepositoriesOptions = (key: string) =>
    queryOptions({
        queryKey: codeHostKeys.project(key),
        queryFn: ({ signal }) => codehostsApi.projectRepositories({ key }, { signal }),
    })

/** What the signed-in person's own account at a host can open, and the project does not have yet. */
export const projectRepositoryChoicesOptions = (key: string, host: string) =>
    queryOptions({
        queryKey: codeHostKeys.choices(key, host),
        queryFn: async ({ signal }) =>
            (await codehostsApi.projectRepositoryChoices({ key, host }, { signal })).items,
        retry: false,
    })

export const addProjectRepositoryOptions = (key: string) =>
    mutationOptions({
        mutationFn: (body: ProjectRepositoryInput) =>
            codehostsApi.addProjectRepository({ key, body }),
    })

export const removeProjectRepositoryOptions = (key: string) =>
    mutationOptions({
        mutationFn: (body: ProjectRepositoryInput) =>
            codehostsApi.removeProjectRepository({ key, body }),
    })

/** Which mentions in a repository link the project's items by themselves. */
export const setRepositoryLinkingOptions = (key: string) =>
    mutationOptions({
        mutationFn: (body: RepositoryLinkingInput) =>
            codehostsApi.setRepositoryLinking({ key, body }),
    })
