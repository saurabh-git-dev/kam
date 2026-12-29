import type { WorkspaceStatusAnswer } from "@kam/api"
import { useQuery } from "@tanstack/react-query"
import { accountStatusOptions, workspaceStatusOptions } from "../../shared/api/hooks/slack"
import { ErrorText } from "../../shared/components/ErrorText"
import { AdvancedSettings } from "./components/Slack/Advanced"
import { AppIcon } from "./components/Slack/AppIcon"
import { AppName } from "./components/Slack/AppName"
import { CreateStep } from "./components/Slack/CreateStep"
import { InstallStep } from "./components/Slack/InstallStep"
import { KeptWorkspace } from "./components/Slack/KeptWorkspace"
import { useSlackChange } from "./hooks/useSlackChange"
import { SlackAccountLink } from "./SlackPersonalAccount"
import { Step, Steps, Summary, type Tone } from "../settings/SettingsParts"

function state(slack: WorkspaceStatusAnswer): [Tone, string] {
    if (slack.connected) return ["ok", "The Slack app is installed in " + slack.teamName + "."]
    if (slack.kept) return ["waiting", "Slack is disconnected. Its data is kept."]
    if (slack.appCreated) return ["waiting", "The Slack app is saved. Install it next."]
    return ["off", "Slack isn’t set up yet. It takes three steps."]
}

export function SlackWorkspaceIntegration({ workspace }: { workspace: string }) {
    const status = useQuery(workspaceStatusOptions(workspace))
    const account = useQuery(accountStatusOptions(workspace))
    const change = useSlackChange(workspace)
    const slack = status.data
    if (!slack)
        return (
            <div className="grid gap-4">
                <h2 className="text-lg font-semibold">Slack</h2>
                {status.isPending && <p role="status">Checking the Slack connection…</p>}
                <ErrorText error={status.error} />
            </div>
        )
    const [tone, title] = state(slack)
    return (
        <div className="grid gap-4">
            <h2 className="text-lg font-semibold">Slack</h2>
            <Summary tone={tone} title={title} />
            <KeptWorkspace slack={slack} workspace={workspace} />
            <Steps label="Set up Slack">
                <CreateStep slack={slack} change={change} />
                <InstallStep slack={slack} change={change} />
                <Step
                    id="slack"
                    number={3}
                    title="Link your Slack account"
                    done={!!account.data?.memberId}
                >
                    {/* Slack comes back to #slack-account after signing in. */}
                    <div id="slack-account" className="grid gap-3">
                        <SlackAccountLink workspace={workspace} place="setup" />
                    </div>
                </Step>
            </Steps>
            <AppName slack={slack} workspace={workspace} />
            {(slack.appCreated || slack.connected) && (
                <>
                    <AdvancedSettings slack={slack} change={change} />
                    <AppIcon slack={slack} workspace={workspace} />
                </>
            )}
        </div>
    )
}
