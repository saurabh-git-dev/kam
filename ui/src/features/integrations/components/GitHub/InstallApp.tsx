import type { GitHubIntegrationAnswer, RegisteredGitHubApp } from "@kam/api"
import { Button, buttonVariants } from "@kam/ui"
import { RefreshCw } from "@kam/ui/icons"
import type { GitHubSetup } from "../../hooks/useGitHubSetup"
import { Connection } from "./Connection"
import { LegacyWebhook } from "./LegacyWebhook"
import { Advanced } from "../../../settings/SettingsParts"

/** What the installed App may do, and what it still needs for checks. */
function Permissions({ app }: { app: RegisteredGitHubApp }) {
    if (!app.permissions) return null
    const { issues, pull_requests, contents, checks } = app.permissions
    return (
        <>
            <p className="text-sm text-muted">
                Approved issues access {issues ?? "none"} · Approved pull request access{" "}
                {pull_requests ?? "none"} · Approved code access {contents ?? "none"} · Approved
                checks access {checks ?? "none"}
            </p>
            {!checks && (
                <p className="text-sm text-muted">
                    To show how the checks of linked pull requests went, add{" "}
                    <strong>Checks: read</strong> under Manage permissions and events on GitHub,
                    then accept the new permission for the installation.
                </p>
            )}
        </>
    )
}

/** Installing the App, or changing its repositories, and refreshing what kam knows of it. */
function Install({ app, setup }: { app: RegisteredGitHubApp; setup: GitHubSetup }) {
    const { github, installed } = setup
    return (
        <div className="grid gap-2">
            {!app.installed && (
                <p className="text-sm text-muted">
                    Waiting for installation. Select the repositories to connect on GitHub.
                </p>
            )}
            <div className="flex flex-wrap gap-3">
                {app.repositoryAccessURL ? (
                    <a
                        className={buttonVariants({ variant: "outline" })}
                        href={app.repositoryAccessURL}
                    >
                        Manage repository access
                    </a>
                ) : (
                    <a className={buttonVariants()} href={app.installURL}>
                        Install GitHub App
                    </a>
                )}
                <Button
                    variant="outline"
                    disabled={github.isFetching}
                    onClick={() => {
                        void github.refetch()
                        if (app.installed) void installed.refetch()
                    }}
                >
                    <RefreshCw aria-hidden />
                    Refresh status
                </Button>
            </div>
            {app.repositoryAccessURL && (
                <Advanced className="" title="Reinstall GitHub App">
                    <ol className="list-decimal space-y-1 pl-5 text-sm text-muted">
                        <li>
                            <a className="underline" href={app.repositoryAccessURL}>
                                Open the installation on GitHub
                            </a>{" "}
                            and choose <strong>Uninstall</strong>.
                        </li>
                        <li>
                            Return here, refresh status, then choose{" "}
                            <strong>Install GitHub App</strong> and select repositories again.
                        </li>
                    </ol>
                </Advanced>
            )}
            <Permissions app={app} />
        </div>
    )
}

/** Step 2: install the App on an account or organization, and the webhooks that come from it. */
export function InstallApp({
    settings,
    setup,
}: {
    settings: GitHubIntegrationAnswer
    setup: GitHubSetup
}) {
    const app = settings.registeredApp
    const pending = !!app && !app.installed
    return (
        <>
            {app ? (
                <Install app={app} setup={setup} />
            ) : (
                <p className="text-sm text-muted">Create the GitHub App in step 1 to install it.</p>
            )}
            {pending && settings.configured ? (
                <Advanced className="" title="Previous webhook-only connection">
                    <Connection settings={settings} setup={setup} />
                </Advanced>
            ) : (
                <Connection settings={settings} setup={setup} />
            )}
            {app?.installed && (
                <p className="text-sm text-muted">
                    Each project chooses its repositories in its own settings, under Repositories.
                </p>
            )}
            {!app && settings.installationId && (
                <LegacyWebhook installation={settings.installationId} configure={setup.configure} />
            )}
        </>
    )
}
