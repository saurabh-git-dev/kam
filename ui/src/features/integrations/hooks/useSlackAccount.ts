import { useMutation, useQuery } from "@tanstack/react-query"
import {
    accountStatusOptions,
    confirmAccountLinkOptions,
    setNotificationsOptions,
    slackKeys,
    startAccountLinkOptions,
    startSlackSignInOptions,
    unlinkAccountOptions,
} from "../../../shared/api/hooks/slack"
import { useAction } from "../../../shared/api/useAction"
import { Refused } from "../../../shared/lib/request"
import { productName } from "../../../shared/lib/product"

export function useSlackAccount(workspace: string) {
    const url = "/api/v1/integrations/slack/account"
    const key = slackKeys.account(workspace)
    const status = useQuery(accountStatusOptions(workspace))
    return { url, key, status }
}

type SlackAction =
    | { type: "challenge" | "confirm"; form: HTMLFormElement }
    | { type: "unlink" | "authorize" }
    | { type: "notifications"; enabled: boolean }

function invalid(type: SlackAction["type"]) {
    if (type === "confirm")
        return "That code is invalid or expired. Try again or request a new code."
    return "Copy your member ID from your profile in the connected Slack workspace."
}

// What a refusal means here, in the words of this page.
function words(error: unknown, type: SlackAction["type"]) {
    if (!(error instanceof Refused) || error.status === 0) return error
    if (error.status === 429) return new Error("Wait a minute before requesting another code.")
    if (error.status === 424)
        return new Error(
            "Ask an admin to update and reinstall the Slack App from the Pilot manifest.",
        )
    if (error.status === 409)
        return new Error(`That Slack account is already linked to another ${productName} account.`)
    if (error.status === 422 && type === "authorize")
        return new Error(
            "This connect link has expired. Run /pilot connect in Slack for a new link.",
        )
    if (error.status === 400 || error.status === 422) return new Error(invalid(type))
    return new Error(
        type === "challenge"
            ? "Slack could not send a linking code. Check the bot connection and try again."
            : "Could not update your Slack account link.",
    )
}

/**
 * Linking someone's Slack account: with Sign in with Slack, with a code that Pilot sends, and unlinking it or turning
 * its direct messages on or off. From is where it started, which Slack comes back to.
 */
export function useSlackLink(
    workspace: string,
    { from, connectToken }: { from: "integration" | "accounts"; connectToken?: string },
) {
    const challenge = useMutation(startAccountLinkOptions())
    const confirmCode = useMutation(confirmAccountLinkOptions())
    const unlink = useMutation(unlinkAccountOptions())
    const authorize = useMutation(startSlackSignInOptions())
    const notifications = useMutation(setNotificationsOptions())
    const signIn = async () => {
        const { authorizeURL } = await authorize.mutateAsync({
            connectToken: connectToken || undefined,
            from,
        })
        const destination = new URL(authorizeURL)
        if (
            destination.origin !== "https://slack.com" ||
            destination.pathname !== "/openid/connect/authorize"
        )
            throw new Error("Invalid Slack authorization URL.")
        location.assign(destination.href)
    }
    const run = async (input: SlackAction) => {
        const field = (name: string) =>
            "form" in input ? String(new FormData(input.form).get(name) ?? "") : ""
        if (input.type === "challenge") return challenge.mutateAsync(field("memberId"))
        if (input.type === "confirm") return confirmCode.mutateAsync(field("code"))
        if (input.type === "notifications") return notifications.mutateAsync(input.enabled)
        if (input.type === "unlink") return unlink.mutateAsync()
        return signIn()
    }
    return useAction(
        {
            mutationFn: async (input: SlackAction) => {
                await run(input).catch((error) => {
                    throw words(error, input.type)
                })
                if ("form" in input) input.form.reset()
            },
        },
        [slackKeys.account(workspace)],
    )
}

export type SlackLink = ReturnType<typeof useSlackLink>
