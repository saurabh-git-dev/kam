import type { AccountStatusAnswer } from "@kam/api"
import { Button, buttonVariants } from "@kam/ui"
import { Link2Off } from "@kam/ui/icons"
import { CopyText } from "../../../../shared/components/CopyLink"
import type { SlackLink } from "../../hooks/useSlackAccount"
import { LinkingCode } from "./LinkingCode"
import { productName } from "../../../../shared/lib/product"

export type Place = "accounts" | "setup" | "connect"

function FromSlack({ team, command }: { team: string; command: string }) {
    const connectCommand = command + " connect"
    return (
        <div className="grid gap-2">
            <p className="text-sm text-ink-faint">
                Or in {team}: open the <strong>{productName}</strong> app, go to its{" "}
                <strong>Messages</strong> tab, send this and open the link it answers with.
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
                    className="font-semibold text-primary-text underline-offset-2 hover:underline"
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
                <p className="text-sm text-ink-faint">
                    Everyone else links their own account under Linked accounts in their settings,
                    or by sending <code>{account.command} connect</code> to the {productName} app in
                    Slack.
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
                    <p className="text-sm text-ink-faint">{signInWords[place]}</p>
                    <Button
                        className="w-fit"
                        disabled={action.isPending}
                        onClick={() => action.mutate({ type: "authorize" })}
                    >
                        {connect ? "Verify and link in Slack" : "Sign in with Slack"}
                    </Button>
                    {!connect && (
                        <FromSlack
                            team={account.teamName ?? "Slack"}
                            command={account.command ?? ""}
                        />
                    )}
                </>
            ) : (
                <p className="text-sm text-ink-faint">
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
