import type { GitHubIntegrationAnswer } from "@kam/api"
import { buttonVariants } from "@kam/ui"
import { ExternalLink } from "@kam/ui/icons"
import type { GitHubSetup } from "../../hooks/useGitHubSetup"
import { RegistrationForm, shownAddress } from "./RegistrationForm"
import { setupError } from "./setup"
import { Advanced } from "../../../settings/SettingsParts"
import { productName } from "../../../../shared/lib/product"

/** Step 1: register the workspace's GitHub App, or what is registered and recreating it. */
export function CreateApp({
    settings,
    setup,
}: {
    settings: GitHubIntegrationAnswer
    setup: GitHubSetup
}) {
    const app = settings.registeredApp
    const failed = setupError()
    const form = (
        <RegistrationForm
            address={settings.address}
            owner={app?.owner}
            replace={!!app}
            localRelay={settings.localRelay}
            register={setup.register}
        />
    )
    return (
        <>
            {failed && <p role="alert">{failed}</p>}
            {!app && form}
            {app && (
                <div className="grid gap-2">
                    <p>
                        Registered as{" "}
                        <strong>
                            {app.owner} / {app.slug}
                        </strong>{" "}
                        at <strong>{shownAddress(settings.address)}</strong>
                    </p>
                    <a
                        className={buttonVariants({ variant: "outline", className: "w-fit" })}
                        href={app.settingsURL}
                    >
                        <ExternalLink aria-hidden />
                        Manage permissions and events on GitHub
                    </a>
                    <Advanced className="" title="OAuth callback URL">
                        <p className="text-sm text-muted">
                            Apps created before account linking need this callback added in their
                            GitHub App settings.
                        </p>
                        <label>
                            GitHub OAuth callback
                            <input
                                readOnly
                                value={
                                    location.origin + "/api/v1/integrations/github/account/callback"
                                }
                                onFocus={(event) => event.currentTarget.select()}
                            />
                        </label>
                    </Advanced>
                    <Advanced className="" title="Recreate GitHub App" defaultOpen={!!failed}>
                        <p className="text-sm text-muted">
                            After GitHub approves the new App, {productName} switches this workspace
                            to it. Install the replacement and reconnect personal accounts.
                        </p>
                        {form}
                    </Advanced>
                </div>
            )}
        </>
    )
}
