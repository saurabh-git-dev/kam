import type { GitHubIntegrationAnswer } from "@kam/api"
import { useQuery } from "@tanstack/react-query"
import { gitHubAccountStatusOptions } from "../../shared/api/hooks/codehosts"
import { ErrorText } from "../../shared/components/ErrorText"
import { LoadingRows } from "../../shared/components/Loading"
import { CreateApp } from "./components/GitHub/CreateApp"
import { InstallApp } from "./components/GitHub/InstallApp"
import { installNote } from "./components/GitHub/setup"
import { GitHubAccount, GitHubAccountLink } from "./GitHubAccount"
import { useGitHubSetup } from "./hooks/useGitHubSetup"
import { Step, Steps, Summary, type Tone } from "../settings/SettingsParts"

// The GitHub integration: the workspace's GitHub App in three steps, after what is true now. The parts are in
// components/GitHub.

function state({ registeredApp: app }: GitHubIntegrationAnswer): [Tone, string] {
    if (app?.installed)
        return ["ok", "The GitHub App " + app.owner + " / " + app.slug + " is installed."]
    if (app) return ["waiting", "The GitHub App is registered. Install it next."]
    return ["off", "No GitHub App yet."]
}

export function GitHub({ workspace }: { workspace: string }) {
    const setup = useGitHubSetup(workspace)
    const account = useQuery(gitHubAccountStatusOptions(workspace))
    const { github } = setup
    if (github.isPending) return <LoadingRows label="Loading integrations" />
    if (!github.data)
        return (
            <div className="grid gap-4">
                <GitHubAccount workspace={workspace} />
                <ErrorText error={github.error} />
            </div>
        )
    const settings = github.data
    const app = settings.registeredApp
    const [tone, title] = state(settings)
    const note = installNote(!!app?.installed)
    return (
        <div className="grid gap-4">
            <h2 className="text-lg font-semibold">GitHub</h2>
            <Summary tone={tone} title={title} />
            {note && <p role="status">{note}</p>}
            <Steps label="Set up GitHub">
                <Step id="github" number={1} title="Create GitHub App" done={!!app}>
                    <CreateApp settings={settings} setup={setup} />
                </Step>
                <Step
                    id="github"
                    number={2}
                    title="Install GitHub App on an Account or Organization"
                    done={!!app?.installed}
                >
                    <InstallApp settings={settings} setup={setup} />
                </Step>
                <Step
                    id="github"
                    number={3}
                    title="Link GitHub Personal Account"
                    done={!!account.data?.linked}
                >
                    {/* GitHub comes back to #github-account after linking. */}
                    <div id="github-account" className="grid gap-2">
                        <GitHubAccountLink workspace={workspace} from="integration" />
                    </div>
                </Step>
            </Steps>
        </div>
    )
}
