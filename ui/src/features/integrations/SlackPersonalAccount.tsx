import { ErrorText } from "../../shared/components/ErrorText"
import { Linked, NotLinked, type Place } from "./components/Slack/AccountState"
import { useSlackAccount, useSlackLink } from "./hooks/useSlackAccount"
import { productName } from "../../shared/lib/product"

// Someone's own Slack account: in their settings, as a step of the Slack integration, or after /pilot connect.

export { useSlackAccount } from "./hooks/useSlackAccount"

/** What Slack said when it sent someone back from signing in. */
function SignInError({ linked }: { linked: boolean }) {
    const error = new URLSearchParams(location.search).get("slackSignIn")
    if (error === "conflict")
        return (
            <p role="alert">
                That Slack account is already linked to another {productName} account.
            </p>
        )
    if (error === "failed" && !linked)
        return (
            <p role="alert">
                Slack sign-in did not complete. Check the connected Slack workspace and try again.
            </p>
        )
    if (error === "mismatch")
        return (
            <p role="alert">
                Use the same Slack account that requested the link. Run <code>/pilot connect</code>{" "}
                again to retry.
            </p>
        )
    return null
}

/** Whether someone's Slack account is linked, and linking it, wherever it is shown. */
export function SlackAccountLink({
    workspace,
    place,
    connectToken,
}: {
    workspace: string
    place: Place
    connectToken?: string
}) {
    const { status } = useSlackAccount(workspace)
    const action = useSlackLink(workspace, {
        from: place === "setup" ? "integration" : "accounts",
        connectToken,
    })
    const account = status.data
    return (
        <>
            {status.isPending && <p role="status">Checking Slack account…</p>}
            <ErrorText error={status.error} />
            {account && !account.available && (
                <p className="text-sm text-muted">
                    Available after the bot connects to the Slack workspace.
                </p>
            )}
            {account?.available && account.memberId && (
                <Linked account={account} place={place} action={action} />
            )}
            {account?.available && !account.memberId && (
                <NotLinked account={account} place={place} action={action} />
            )}
            <SignInError linked={!!account?.memberId} />
            <ErrorText error={action.error} />
        </>
    )
}

/** Someone's Slack account in their own settings, or after /pilot connect with its token. */
export function SlackPersonalAccount({
    workspace,
    connectToken,
}: {
    workspace: string
    connectToken?: string
}) {
    return (
        <section
            id="slack-account"
            aria-label="Slack personal account"
            className="grid gap-3 rounded-xl border border-line bg-panel p-4"
        >
            <h3 className="text-base font-semibold">
                {connectToken ? "Connect your Slack account" : "Slack"}
            </h3>
            {!connectToken && (
                <p className="text-sm text-muted">
                    For working with {productName} from Slack as yourself: ask Pilot, make work
                    items from messages, and get your notifications as direct messages.
                </p>
            )}
            <SlackAccountLink
                workspace={workspace}
                place={connectToken ? "connect" : "accounts"}
                connectToken={connectToken}
            />
        </section>
    )
}
