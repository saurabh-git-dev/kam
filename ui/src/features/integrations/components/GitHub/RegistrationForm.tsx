import type { UseMutationResult } from "@tanstack/react-query"
import { Button } from "@kam/ui"
import { ErrorText } from "../../../../shared/components/ErrorText"
import type { Registration } from "../../hooks/useGitHubSetup"
import { productName } from "../../../../shared/lib/product"

const webhookPath = "/api/webhooks/github"

/** An address of GitHub as people write it, such as github.com. */
export const shownAddress = (address: string) => address.replace(/^https:\/\//, "")

/** Registers a GitHub App for this workspace, or a replacement for the one it has. */
export function RegistrationForm({
    address,
    owner,
    replace,
    localRelay,
    register,
}: {
    address: string
    owner?: string
    replace: boolean
    localRelay: boolean
    register: UseMutationResult<void, Error, Registration>
}) {
    const local = ["localhost", "127.0.0.1", "[::1]"].includes(location.hostname)
    return (
        <form
            aria-label={replace ? "Recreate GitHub App" : "Create GitHub App"}
            className="grid gap-3 rounded-lg border border-line p-3"
            onSubmit={(event) => {
                event.preventDefault()
                register.mutate({
                    fields: Object.fromEntries(new FormData(event.currentTarget)) as Record<
                        string,
                        string
                    >,
                    replace,
                })
            }}
        >
            <label>
                GitHub address
                <input
                    name="address"
                    autoComplete="off"
                    required
                    maxLength={200}
                    defaultValue={shownAddress(address)}
                />
            </label>
            <p className="text-sm text-muted">
                github.com, or the address of your GitHub Enterprise server.
            </p>
            <label>
                GitHub username or organization
                <input
                    name="account"
                    autoComplete="off"
                    required
                    maxLength={39}
                    defaultValue={owner}
                    pattern="[A-Za-z0-9][A-Za-z0-9\-]{0,38}"
                />
            </label>
            <label>
                GitHub App name
                <input name="appName" required maxLength={120} />
            </label>
            <label>
                Public webhook URL
                <input
                    name="webhookURL"
                    type="url"
                    placeholder={
                        local
                            ? "https://your-tunnel.example" + webhookPath
                            : location.origin + webhookPath
                    }
                    required={local && !localRelay}
                />
            </label>
            {localRelay && (
                <p className="text-sm text-muted">
                    {productName} will use the configured development webhook URL if you leave this
                    blank.
                </p>
            )}
            <p className="text-sm text-muted">
                GitHub will ask you to approve App creation. {productName} requests read access to
                Issues and Pull requests.
            </p>
            <Button type="submit" className="w-fit" disabled={register.isPending}>
                {replace ? "Create replacement App on GitHub" : "Create GitHub App"}
            </Button>
            <ErrorText error={register.error} />
        </form>
    )
}
