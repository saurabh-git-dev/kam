import type { WorkspaceStatusAnswer } from "@kam/api"
import { useMutation } from "@tanstack/react-query"
import { Button } from "@kam/ui"
import { CircleCheck, Link2Off } from "@kam/ui/icons"
import {
    disconnectWorkspaceOptions,
    startInstallOptions,
    verifyWorkspaceOptions,
} from "../../../../shared/api/hooks/slack"
import { confirm } from "../../../../shared/lib/confirm"
import { fullText } from "../../../../shared/lib/dates"
import { openInstall, type Note, type SlackChange } from "../../hooks/useSlackChange"
import { ChangeNote } from "./ChangeNote"
import { Step } from "../../../settings/SettingsParts"
import { productName } from "../../../../shared/lib/product"

const installResults: Record<string, Note> = {
    done: { text: "The Slack app is installed. Each person links their own account in step 3." },
    cancelled: { text: "The install was cancelled in Slack. Nothing changed." },
    replace: {
        text: "The Slack app was installed in another workspace. Choose whether it replaces the one kept.",
    },
    mismatch: {
        text: "Slack approved a different app or workspace. Try again and choose the workspace this app belongs to.",
        error: true,
    },
    failed: {
        text: "The Slack app could not be installed. Try again. If it keeps failing, check the Client ID and Client Secret.",
        error: true,
    },
}

const iconRefusals: Record<string, string> = {
    token: "Slack did not accept the app configuration token",
    access: "the app configuration token may not change this app",
    busy: "Slack takes a new icon only about once a minute",
    picture: "Slack did not accept the picture",
    failed: "Slack did not answer as expected",
}

function Installed({ slack, change }: { slack: WorkspaceStatusAnswer; change: SlackChange }) {
    const verify = useMutation(verifyWorkspaceOptions())
    const disconnect = useMutation(disconnectWorkspaceOptions())
    return (
        <div className="flex flex-wrap items-center gap-x-4 gap-y-2 text-sm text-ink-faint">
            {slack.verifiedAt && <span>Last verified {fullText(slack.verifiedAt)}</span>}
            <Button
                variant="outline"
                size="sm"
                disabled={!!change.busy}
                onClick={() =>
                    void change.run("verify", "install", async () => {
                        await verify.mutateAsync()
                        return "The connection works."
                    })
                }
            >
                <CircleCheck aria-hidden />
                Verify connection
            </Button>
            <Button
                variant="destructive"
                size="sm"
                disabled={!!change.busy}
                onClick={() =>
                    confirm(
                        {
                            title: "Disconnect Slack?",
                            about: `The Slack app stops working until you connect it again. Linked threads and people’s linked accounts are kept; the saved credentials are removed from ${productName}, so you enter the app’s details again to connect. The app stays in Slack until you delete it there.`,
                            action: "Disconnect",
                            danger: true,
                        },
                        () =>
                            void change.run(
                                "disconnect",
                                "install",
                                async () => void (await disconnect.mutateAsync()),
                            ),
                    )
                }
            >
                <Link2Off aria-hidden />
                Disconnect
            </Button>
        </div>
    )
}

export function InstallStep({
    slack,
    change,
}: {
    slack: WorkspaceStatusAnswer
    change: SlackChange
}) {
    const start = useMutation(startInstallOptions())
    const search = new URLSearchParams(location.search)
    const result = installResults[search.get("slackInstall") ?? ""]
    const iconRefusal = iconRefusals[search.get("slackIcon") ?? ""]
    return (
        <Step id="slack" number={2} title="Install the Slack app" done={slack.connected}>
            {slack.connected && <Installed slack={slack} change={change} />}
            {!slack.connected && slack.appCreated && (
                <Button
                    className="w-fit"
                    disabled={!!change.busy}
                    onClick={() =>
                        void change.run("install", "install", () => openInstall(start.mutateAsync))
                    }
                >
                    {change.busy === "install" ? "Opening Slack…" : "Install the Slack app"}
                </Button>
            )}
            {!slack.connected && !slack.appCreated && (
                <p className="text-sm text-ink-faint">Available after step 1.</p>
            )}
            {!change.busy && <ChangeNote note={result} />}
            {!change.busy && iconRefusal && (
                <p className="text-sm text-ink-faint">
                    The app’s icon wasn’t set, because {iconRefusal}. Everything else works. You can
                    set it under <strong>App icon</strong> below.
                </p>
            )}
            <ChangeNote note={change.noteOf("install")} />
        </Step>
    )
}
