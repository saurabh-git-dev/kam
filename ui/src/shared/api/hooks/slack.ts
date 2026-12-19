// Slack: the workspace's connection, its Slack app, and each person's own Slack account, on the generated client
// (ATL-225).
import {
    SlackApi,
    type ConfigureCommandsInput,
    type ConfigureSignInInput,
    type ConnectAppInput,
    type SaveAppCredentialsInput,
    type SetAppNameInput,
} from "@kam/api"
import { mutationOptions, queryOptions } from "@tanstack/react-query"
import { configuration } from "../client"

export const slackApi = /* @__PURE__ */ new SlackApi(configuration)

export const slackKeys = {
    workspace: (workspace: string) => ["workspace-integrations", workspace, "slack"] as const,
    account: (workspace: string) => ["slack-account", workspace] as const,
}

/** How far the Slack connection of the workspace is set up. */
export const workspaceStatusOptions = (workspace: string) =>
    queryOptions({
        queryKey: slackKeys.workspace(workspace),
        queryFn: ({ signal }) => slackApi.workspaceStatus({ signal }),
    })

/** Whether the signed-in person's Slack account is linked. */
export const accountStatusOptions = (workspace: string) =>
    queryOptions({
        queryKey: slackKeys.account(workspace),
        queryFn: ({ signal }) => slackApi.accountStatus({ signal }),
    })

export const connectAppOptions = () =>
    mutationOptions({ mutationFn: (body: ConnectAppInput) => slackApi.connectApp({ body }) })

export const removeSlackAppOptions = () =>
    mutationOptions({ mutationFn: () => slackApi.removeSlackApp() })

export const discardAppOptions = () => mutationOptions({ mutationFn: () => slackApi.discardApp() })

export const updateAppOptions = () => mutationOptions({ mutationFn: () => slackApi.updateApp() })

/** The app's name in Slack; it renames the installed app when kam may. */
export const setAppNameOptions = () =>
    mutationOptions({ mutationFn: (body: SetAppNameInput) => slackApi.setAppName({ body }) })

export const saveAppCredentialsOptions = () =>
    mutationOptions({
        mutationFn: (body: SaveAppCredentialsInput) => slackApi.saveAppCredentials({ body }),
    })

/** Where to install the Slack app: Slack's address to go to. */
export const startInstallOptions = () =>
    mutationOptions({ mutationFn: () => slackApi.startInstall() })

export const verifyWorkspaceOptions = () =>
    mutationOptions({ mutationFn: () => slackApi.verifyWorkspace() })

export const disconnectWorkspaceOptions = () =>
    mutationOptions({ mutationFn: () => slackApi.disconnectWorkspace() })

export const configureSignInOptions = () =>
    mutationOptions({
        mutationFn: (body: ConfigureSignInInput) => slackApi.configureSignIn({ body }),
    })

export const configureCommandsOptions = () =>
    mutationOptions({
        mutationFn: (body: ConfigureCommandsInput) => slackApi.configureCommands({ body }),
    })

/** Where to sign in with Slack to link the person's account; connectToken comes from /pilot connect. */
export const startSlackSignInOptions = () =>
    mutationOptions({
        mutationFn: ({
            connectToken,
            from,
        }: {
            connectToken?: string
            from: "accounts" | "integration"
        }) => slackApi.startSlackSignIn({ body: { connectToken, from } }),
    })

/** Sends the person a linking code in Slack. */
export const startAccountLinkOptions = () =>
    mutationOptions({
        mutationFn: (memberId: string) => slackApi.startAccountLink({ body: { memberId } }),
    })

export const confirmAccountLinkOptions = () =>
    mutationOptions({
        mutationFn: (code: string) => slackApi.confirmAccountLink({ body: { code } }),
    })

export const unlinkAccountOptions = () =>
    mutationOptions({ mutationFn: () => slackApi.unlinkAccount() })

export const setNotificationsOptions = () =>
    mutationOptions({
        mutationFn: (enabled: boolean) => slackApi.setNotifications({ body: { enabled } }),
    })

// A work item's Slack threads and messages. url is the item's address, which names it in the keys.

export const listItemThreadsOptions = (url: string, at: { key: string; item: string }) =>
    queryOptions({
        queryKey: ["slack-threads", url] as const,
        queryFn: async ({ signal }) => (await slackApi.listItemThreads(at, { signal })).items,
    })

/** The Slack messages comments came from, and the shared copies of comments. */
export const listCommentMessagesOptions = (url: string, at: { key: string; item: string }) =>
    queryOptions({
        queryKey: ["slack-messages", url] as const,
        queryFn: async ({ signal }) => (await slackApi.listCommentMessages(at, { signal })).items,
    })
