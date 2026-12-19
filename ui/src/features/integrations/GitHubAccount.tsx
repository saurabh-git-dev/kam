import type { GitHubAccountStatusAnswer } from "@kam/api"
import { useMutation, useQuery } from "@tanstack/react-query"
import { Button } from "@kam/ui"
import { Link2, Link2Off } from "@kam/ui/icons"
import {
    codeHostKeys,
    gitHubAccountStatusOptions,
    startGitHubAccountOptions,
    unlinkGitHubAccountOptions,
} from "../../shared/api/hooks/codehosts"
import { useAction } from "../../shared/api/useAction"
import { ErrorText } from "../../shared/components/ErrorText"

const failure = "Could not update your GitHub account connection."

function State({ account }: { account: GitHubAccountStatusAnswer }) {
    if (account.linked)
        return (
            <p>
                Connected as{" "}
                <a
                    href={"https://github.com/" + account.login}
                    target="_blank"
                    rel="noreferrer"
                    className="font-semibold text-accent underline-offset-2 hover:underline"
                >
                    {account.login}
                </a>
            </p>
        )
    if (account.available) return <p className="text-muted">Not connected yet.</p>
    return <p className="text-muted">Available after the GitHub App is created.</p>
}

/**
 * Whether someone's GitHub account is linked, and linking or unlinking it. From is where linking started, which GitHub
 * comes back to: the integration's setup or someone's accounts.
 */
export function GitHubAccountLink({
    workspace,
    from,
}: {
    workspace: string
    from: "integration" | "accounts"
}) {
    const account = useQuery(gitHubAccountStatusOptions(workspace))
    const start = useMutation(startGitHubAccountOptions())
    const authorize = useMutation({
        mutationFn: async () => {
            const { authorizeURL } = await start.mutateAsync(from).catch(() => {
                throw new Error(failure)
            })
            const destination = new URL(authorizeURL)
            if (destination.origin !== "https://github.com")
                throw new Error("Invalid GitHub authorization URL.")
            location.assign(destination.href)
        },
    })
    const unlink = useAction(unlinkGitHubAccountOptions(), [codeHostKeys.gitHubAccount(workspace)])
    const busy = authorize.isPending || unlink.isPending
    const failed = new URLSearchParams(location.search).get("githubAccount") === "failed"
    if (account.isError) return <ErrorText error={account.error} />
    if (account.isPending) return <p role="status">Checking account link…</p>
    return (
        <>
            <State account={account.data} />
            {account.data.available && (
                <div className="flex flex-wrap gap-2">
                    <Button
                        variant="outline"
                        disabled={busy}
                        onClick={() => {
                            unlink.reset()
                            authorize.mutate()
                        }}
                    >
                        <Link2 aria-hidden />
                        {account.data.linked
                            ? "Reconnect GitHub account"
                            : "Connect GitHub account"}
                    </Button>
                    {account.data.linked && (
                        <Button
                            variant="outline"
                            disabled={busy}
                            onClick={() => {
                                authorize.reset()
                                unlink.mutate()
                            }}
                        >
                            <Link2Off aria-hidden />
                            Disconnect GitHub account
                        </Button>
                    )}
                </div>
            )}
            {failed && (
                <p role="alert">
                    GitHub authorization did not finish. Check the App’s callback URL or try
                    connecting again.
                </p>
            )}
            <ErrorText error={authorize.error} />
            {unlink.error && <p role="alert">{failure}</p>}
        </>
    )
}

/** Someone's GitHub account, in their own settings. */
export function GitHubAccount({ workspace }: { workspace: string }) {
    return (
        <section
            id="github-account"
            aria-label="GitHub account"
            className="grid gap-2 rounded-xl border border-line bg-panel p-4"
        >
            <h2 className="text-base font-semibold">GitHub</h2>
            <p className="text-sm text-muted">
                For seeing issues, pull requests and commits that are linked to work items, and for
                linking them. You only see repositories that you can open on GitHub. Pilot reads
                them as you too.
            </p>
            <GitHubAccountLink workspace={workspace} from="accounts" />
        </section>
    )
}
