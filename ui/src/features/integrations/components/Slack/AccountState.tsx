import type { AccountStatusAnswer } from "@kam/api"
import { Button, buttonVariants } from "@kam/ui"
import { Link2Off } from "@kam/ui/icons"
import { CopyText } from "../../../../shared/components/linked"
import type { SlackLink } from "../../hooks/useSlackAccount"
import { LinkingCode } from "./LinkingCode"

const connectCommand = "/pilot connect"

/** Where the account is shown: someone's own settings, the integration's setup, or a link from /pilot connect. */
export type Place = "accounts" | "setup" | "connect"

/** How to link from Slack itself, with the command ready to copy. */
function FromSlack({ team }: { team: string }) {
    return (
        <div className="grid gap-2">
            <p className="text-sm text-muted">
                Or in {team}: open <strong>Pilot</strong>, go to its <strong>Messages</strong> tab,
                send this and open the link Pilot answers with.
            </p>
            <div className="flex w-fit items-center gap-2 rounded-md border border-line px-3 py-1.5">
                <code>{connectCommand}</code>
                <CopyText
                    label="Copy the command"
                    text={() => connectCommand}
                    className={buttonVariants({ variant: "ghost", size: "icon-xs" })}
                />
            </div>
        </div>
    )
}

/** A linked account: its workspace, its direct messages, and unlinking it. */
export function Linked({
    account,
    place,
    action,
}: {
    account: AccountStatusAnswer
    place: Place
    action: SlackLink
}) {
    return (
        <>
            <p>
                Linked to{" "}
                <a
                    href={"https://app.slack.com/client/" + account.teamId}
                    target="_blank"
                    rel="noreferrer"
                    className="font-semibold text-accent underline-offset-2 hover:underline"
                >
                    {account.teamName}
                </a>
            </p>
            <label className="flex items-center gap-2">
                <input
                    type="checkbox"
                    className="w-auto"
                    checked={!!account.notifications}
                    disabled={action.isPending}
                    onChange={(event) =>
                        action.mutate({ type: "notifications", enabled: event.target.checked })
                    }
                />
                Allow direct messages for my selected notifications
            </label>
            <Button
                variant="outline"
                className="w-fit"
                disabled={action.isPending}
                onClick={() => action.mutate({ type: "unlink" })}
            >
                <Link2Off aria-hidden />
                Unlink Slack account
            </Button>
            {place === "setup" && account.signInReady && (
                <p className="text-sm text-muted">
                    Everyone else links their own account under Linked accounts in their settings,
                    or by sending <code>{connectCommand}</code> to Pilot in Slack.
                </p>
            )}
        </>
    )
}

const signInWords: Record<Place, string> = {
    connect: "Confirm the Slack account you used to open this link.",
    setup: "Everyone links their own Slack account once: here, or under Linked accounts in their own settings.",
    accounts: "Link your Slack account once, here or from Slack.",
}

/** An account that is not linked yet: Sign in with Slack, from Slack, or with a code. */
export function NotLinked({
    account,
    place,
    action,
}: {
    account: AccountStatusAnswer
    place: Place
    action: SlackLink
}) {
    const connect = place === "connect"
    return (
        <>
            {account.signInReady ? (
                <>
                    <p className="text-sm text-muted">{signInWords[place]}</p>
                    <Button
                        className="w-fit"
                        disabled={action.isPending}
                        onClick={() => action.mutate({ type: "authorize" })}
                    >
                        {connect ? "Verify and link in Slack" : "Sign in with Slack"}
                    </Button>
                    {!connect && <FromSlack team={account.teamName ?? "Slack"} />}
                </>
            ) : (
                <p className="text-sm text-muted">
                    {connect
                        ? "Ask an admin to configure Sign in with Slack."
                        : "Ask an admin to configure Sign in with Slack, or use a private linking code."}
                </p>
            )}
            {!connect && (!account.signInReady || account.codePending) && (
                <LinkingCode account={account} action={action} />
            )}
        </>
    )
}
