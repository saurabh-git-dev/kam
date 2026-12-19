import { Button, buttonVariants } from "@kam/ui"
import { Bell } from "@kam/ui/icons"
import { AppLink } from "../../../../shared/components/AppLink"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { PushDevice } from "../../../integrations/Integrations"
import type { NotificationsState } from "../../hooks/useNotifications"
import { Steps } from "../../../settings/SettingsParts"
import { productName } from "../../../../shared/lib/product"

/** Slack: where its messages go, or the steps to get them, and a test message. */
export function SlackSetup({ state }: { state: NotificationsState }) {
    const { account, slackStatus, setup, slackTest } = state
    if (slackStatus.isPending) return <p className="text-xs text-muted">Checking Slack…</p>
    if (!account) return null
    const linked = !!account.memberId
    const ready = account.available && linked && account.notifications
    return (
        <div className="grid gap-3">
            {account.available && !ready && (
                <Steps
                    className=""
                    label="Get Slack messages"
                    steps={[
                        {
                            title: "Link your Slack account",
                            about: `In your linked accounts, so ${productName} knows who you are in Slack.`,
                            done: linked,
                        },
                        {
                            title: "Allow direct messages",
                            about: "Also in your linked accounts.",
                            done: linked && account.notifications,
                        },
                        { title: "Send a test message", about: "It comes as a direct message." },
                    ]}
                />
            )}
            <div className="flex flex-wrap items-center gap-2 text-xs">
                <span className={setup.slack ? "text-rose-500" : "text-muted"}>
                    {setup.slack ?? "Messages go to " + account.teamName + "."}
                </span>
                {account.available && (
                    <AppLink
                        className={buttonVariants({ variant: "outline", size: "sm" })}
                        href="/settings/accounts"
                    >
                        {linked ? "Manage" : "Link Slack"}
                    </AppLink>
                )}
                {ready && (
                    <Button
                        variant="outline"
                        size="sm"
                        disabled={slackTest.isPending}
                        onClick={() => slackTest.mutate()}
                    >
                        <Bell />
                        {slackTest.isPending ? "Sending…" : "Send test message"}
                    </Button>
                )}
                <ErrorText error={slackTest.error} className="text-rose-500" />
                {slackTest.isSuccess && (
                    <span role="status" className="text-accent">
                        Test sent. Check your direct messages.
                    </span>
                )}
            </div>
        </div>
    )
}

/** Email: where the summaries go, or why there are none. */
export function EmailSetup({ problem, email }: { problem?: string; email: string }) {
    return (
        <p className={"text-xs " + (problem ? "text-rose-500" : "text-muted")}>
            {problem ?? "Summaries go to " + email + "."}
        </p>
    )
}

/** Web Push: this browser's switch and test. */
export function WebSetup({ workspace }: { workspace: string }) {
    return (
        <div className="rounded-xl border bg-panel px-4 py-3 text-xs">
            <PushDevice workspace={workspace} />
        </div>
    )
}
