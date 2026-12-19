import { Button } from "@kam/ui"
import { ErrorText } from "../../../../shared/components/ErrorText"
import type { GitHubSetup } from "../../hooks/useGitHubSetup"
import { Advanced } from "../../../settings/SettingsParts"

/** A new secret for a webhook-only installation from before the GitHub App. */
export function LegacyWebhook({
    installation,
    configure,
}: {
    installation: number
    configure: GitHubSetup["configure"]
}) {
    return (
        <Advanced className="" title="Legacy webhook maintenance">
            <form
                className="flex flex-wrap items-end gap-3"
                onSubmit={(event) => {
                    event.preventDefault()
                    const form = event.currentTarget
                    configure.mutate(
                        {
                            installationId: installation,
                            webhookSecret: String(new FormData(form).get("webhookSecret")),
                        },
                        { onSuccess: () => form.reset() },
                    )
                }}
            >
                <label className="grow">
                    Replacement webhook secret
                    <input
                        name="webhookSecret"
                        type="password"
                        autoComplete="new-password"
                        minLength={32}
                        maxLength={512}
                        required
                    />
                </label>
                <Button type="submit" disabled={configure.isPending}>
                    Save webhook secret
                </Button>
            </form>
            <ErrorText error={configure.error} />
            {configure.isSuccess && <p role="status">Webhook secret saved.</p>}
        </Advanced>
    )
}
