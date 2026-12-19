import type { WorkspaceStatusAnswer } from "@kam/api"
import type { FormEvent } from "react"
import { useMutation } from "@tanstack/react-query"
import { Button, buttonVariants } from "@kam/ui"
import { ExternalLink, RefreshCw } from "@kam/ui/icons"
import { discardAppOptions, saveAppCredentialsOptions } from "../../../../shared/api/hooks/slack"
import { confirm } from "../../../../shared/lib/confirm"
import type { SlackChange } from "../../hooks/useSlackChange"
import { ChangeNote } from "./ChangeNote"
import { TokenField } from "./TokenField"
import { Step } from "../../../settings/SettingsParts"
import { productName } from "../../../../shared/lib/product"

/** Creating the app in Slack from Pilot's manifest, and pasting its credentials here. */
function Credentials({ slack, change }: { slack: WorkspaceStatusAnswer; change: SlackChange }) {
    const save = useMutation(saveAppCredentialsOptions())
    function submit(event: FormEvent<HTMLFormElement>) {
        event.preventDefault()
        const form = event.currentTarget
        const value = (name: string) => String(new FormData(form).get(name) ?? "").trim()
        void change.run(
            "save",
            "create",
            async () => {
                await save.mutateAsync({
                    clientId: value("clientId"),
                    clientSecret: value("clientSecret"),
                    signingSecret: value("signingSecret"),
                    refreshToken: value("refreshToken") || undefined,
                })
                return "Saved. Install Pilot in step 2."
            },
            form,
        )
    }
    return (
        <>
            <p>
                Slack opens in a new tab with Pilot already filled in. Choose your workspace and
                click <strong>Create</strong>, then come back to this tab.
            </p>
            {slack.publicEndpoints ? (
                <a
                    className={buttonVariants({ className: "w-fit" })}
                    href={slack.createAppURL}
                    target="_blank"
                    rel="noopener noreferrer"
                >
                    <ExternalLink aria-hidden />
                    Create Slack app
                </a>
            ) : (
                <p className="text-sm text-muted">
                    Slack needs a public HTTPS address for {productName} before the app can be
                    created.
                </p>
            )}
            <form className="grid gap-3" onSubmit={submit}>
                <p>
                    On the page Slack shows next, open{" "}
                    <strong>Basic Information → App Credentials</strong> and paste these here.
                </p>
                <label>
                    Client ID
                    <input name="clientId" autoComplete="off" maxLength={128} required />
                </label>
                <label>
                    Client Secret
                    <input
                        name="clientSecret"
                        type="password"
                        autoComplete="new-password"
                        maxLength={512}
                        required
                    />
                </label>
                <label>
                    Signing Secret
                    <input
                        name="signingSecret"
                        type="password"
                        autoComplete="new-password"
                        maxLength={512}
                        required
                    />
                </label>
                <TokenField optional />
                <Button type="submit" className="w-fit" disabled={!!change.busy}>
                    {change.busy === "save" ? "Saving…" : "Save"}
                </Button>
            </form>
        </>
    )
}

/** Step 1: the Slack app, created and its credentials saved, or starting over. */
export function CreateStep({
    slack,
    change,
}: {
    slack: WorkspaceStatusAnswer
    change: SlackChange
}) {
    const discard = useMutation(discardAppOptions())
    const saved = slack.appCreated || slack.connected
    return (
        <Step id="slack" number={1} title="Create the Slack app" done={saved}>
            {saved ? (
                <>
                    <p className="text-sm text-muted">
                        The app’s credentials are saved
                        {slack.appConnected && ", with the app configuration token"}.
                    </p>
                    {!slack.connected && (
                        <Button
                            variant="outline"
                            className="w-fit"
                            disabled={!!change.busy}
                            onClick={() =>
                                confirm(
                                    {
                                        title: "Forget this app and start over?",
                                        about: "It stays in Slack until you delete it there.",
                                        action: "Start over",
                                        danger: true,
                                    },
                                    () =>
                                        void change.run(
                                            "discard",
                                            "create",
                                            async () => void (await discard.mutateAsync()),
                                        ),
                                )
                            }
                        >
                            <RefreshCw aria-hidden />
                            Start over
                        </Button>
                    )}
                </>
            ) : (
                <Credentials slack={slack} change={change} />
            )}
            <ChangeNote note={change.noteOf("create")} />
        </Step>
    )
}
