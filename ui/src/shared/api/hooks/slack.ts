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

export const workspaceStatusOptions = (workspace: string) =>
    queryOptions({
        queryKey: slackKeys.workspace(workspace),
        queryFn: ({ signal }) => slackApi.workspaceStatus({ signal }),
    })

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

/** Gives the installed app in Slack a picture, which kam keeps, or without one the logo of this kam. */
export const setAppIconOptions = () =>
    mutationOptions({
        mutationFn: (picture?: File) =>
            picture ? slackApi.uploadAppIcon({ body: picture }) : slackApi.setAppIcon(),
    })

/** The app's name and slash command in Slack; it changes the installed app when kam may. */
export const setAppNameOptions = () =>
    mutationOptions({ mutationFn: (body: SetAppNameInput) => slackApi.setAppName({ body }) })

export const saveAppCredentialsOptions = () =>
    mutationOptions({
        mutationFn: (body: SaveAppCredentialsInput) => slackApi.saveAppCredentials({ body }),
    })

export const startInstallOptions = () =>
    mutationOptions({ mutationFn: () => slackApi.startInstall() })

export const verifyWorkspaceOptions = () =>
    mutationOptions({ mutationFn: () => slackApi.verifyWorkspace() })

export const disconnectWorkspaceOptions = () =>
    mutationOptions({ mutationFn: () => slackApi.disconnectWorkspace() })

/** Removes the workspace kept while Slack is disconnected, with what was linked to it. */
export const removeWorkspaceOptions = () =>
    mutationOptions({ mutationFn: () => slackApi.removeWorkspace() })

/** Answers an install of another workspace than the one kept: true replaces that one, false drops the install. */
export const replaceWorkspaceOptions = () =>
    mutationOptions({
        mutationFn: (replace: boolean) => slackApi.replaceWorkspace({ body: { replace } }),
    })

export const configureSignInOptions = () =>
    mutationOptions({
        mutationFn: (body: ConfigureSignInInput) => slackApi.configureSignIn({ body }),
    })

export const configureCommandsOptions = () =>
    mutationOptions({
        mutationFn: (body: ConfigureCommandsInput) => slackApi.configureCommands({ body }),
    })

/** Where to sign in with Slack to link the person's account; connectToken comes from the app's connect command. */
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

export const listCommentMessagesOptions = (url: string, at: { key: string; item: string }) =>
    queryOptions({
        queryKey: ["slack-messages", url] as const,
        queryFn: async ({ signal }) => (await slackApi.listCommentMessages(at, { signal })).items,
    })
