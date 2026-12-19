import type { GitHubIntegrationAnswer } from "@kam/api"
import { Button } from "@kam/ui"
import { RefreshCw } from "@kam/ui/icons"
import { fullText } from "../../../../shared/lib/dates"
import type { GitHubSetup } from "../../hooks/useGitHubSetup"
import { productName } from "../../../../shared/lib/product"

function why(rejection: string | null) {
    if (rejection === "signature_mismatch")
        return `The signature didn’t match the request body. Check that GitHub and ${productName} use the same webhook secret. If they do, a relay such as Smee may have changed the JSON bytes. Use an HTTPS tunnel that preserves the body.`
    return (
        (rejection === "missing_signature"
            ? "The signature header was missing."
            : "The signature header had an invalid format.") +
        " Check that GitHub has a webhook secret and that the relay forwards the signature header."
    )
}

/** Why kam refused the last webhook, when nothing came through after it. */
function Rejection({ settings, app }: { settings: GitHubIntegrationAnswer; app: boolean }) {
    const status = settings.webhookStatus
    const lastSuccess = Math.max(
        settings.lastDelivery ? Date.parse(settings.lastDelivery) : 0,
        status?.lastPingAt ? Date.parse(status.lastPingAt) : 0,
    )
    if (!status?.lastRejectedAt || Date.parse(status.lastRejectedAt) <= lastSuccess) return null
    return (
        <div role="alert" className="rounded-lg border border-line p-3">
            <p className="font-semibold">
                {productName} rejected a webhook for the{" "}
                {app ? "connected GitHub App" : "webhook-only connection"} with HTTP 401
            </p>
            <p className="text-sm text-muted">{fullText(status.lastRejectedAt)}</p>
            <p>{why(status.lastRejection)}</p>
        </div>
    )
}

/** The repositories that the installed App may read. */
function Installed({ installed }: { installed: GitHubSetup["installed"] }) {
    const done = installed.isSuccess && !installed.isFetching
    return (
        <div className="grid gap-2">
            <h4 className="font-semibold">Installed repositories</h4>
            {installed.isFetching && (
                <p role="status" className="text-sm text-muted">
                    Loading installed repositories…
                </p>
            )}
            {installed.isError && <p role="status">{installed.error.message}</p>}
            {done && installed.data.length > 0 && (
                <ul className="space-y-1 text-sm">
                    {installed.data.map((repo) => (
                        <li key={repo.id}>{repo.full_name}</li>
                    ))}
                </ul>
            )}
            {done && installed.data.length === 0 && (
                <p className="text-sm text-muted">
                    Grant access to repositories in the GitHub App installation.
                </p>
            )}
        </div>
    )
}

/** The installation that GitHub sends webhooks for, and what arrived last. */
export function Connection({
    settings,
    setup: { github, installed },
}: {
    settings: GitHubIntegrationAnswer
    setup: GitHubSetup
}) {
    const app = settings.registeredApp
    if (!settings.configured) return null
    return (
        <>
            <div className="flex flex-wrap items-center gap-3">
                <p className="text-sm text-muted">
                    {app?.installed ? "Installed" : "Webhook-only installation"} ·{" "}
                    {settings.installationId}
                </p>
                {!app && (
                    <Button variant="outline" onClick={() => github.refetch()}>
                        <RefreshCw aria-hidden />
                        Refresh status
                    </Button>
                )}
            </div>
            {settings.webhookStatus?.lastPingAt && (
                <p className="text-sm text-muted">
                    Webhook ping verified {fullText(settings.webhookStatus.lastPingAt)}
                </p>
            )}
            <Rejection settings={settings} app={!!app?.installed} />
            {app?.installed && <Installed installed={installed} />}
            <div className="grid gap-2 border-t border-line pt-3">
                <h4 className="font-semibold">Verify webhook delivery</h4>
                <p className="text-sm text-muted">
                    Open or edit a test issue in an installed repository, then select{" "}
                    <strong>Refresh status</strong>.
                </p>
                <p role="status" className="text-sm">
                    {settings.lastDelivery
                        ? "Last event received · " +
                          (settings.lastEvent ? settings.lastEvent + " · " : "") +
                          fullText(settings.lastDelivery)
                        : "Waiting for a GitHub event."}
                </p>
            </div>
        </>
    )
}
