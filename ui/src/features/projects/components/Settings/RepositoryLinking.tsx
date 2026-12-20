import type { ProjectRepository, RepositoryLinkingInput } from "@kam/api"
import { Switch } from "@kam/ui"
import { codeHostKeys, setRepositoryLinkingOptions } from "../../../../shared/api/hooks/codehosts"
import { useAction } from "../../../../shared/api/useAction"
import { ErrorText } from "../../../../shared/components/ErrorText"

type Kind = "linkPullRequests" | "linkIssues" | "linkBranches" | "linkCommits"

const kinds: [Kind, string][] = [
    ["linkPullRequests", "Pull requests"],
    ["linkIssues", "Issues"],
    ["linkBranches", "Branches"],
    ["linkCommits", "Commits"],
]

/** The switches of one repository: which mentions link items by themselves. Linking by hand always works. */
export function RepositoryLinking({
    projectKey,
    repo,
}: {
    projectKey: string
    repo: ProjectRepository
}) {
    const write = useAction(setRepositoryLinkingOptions(projectKey), [
        codeHostKeys.project(projectKey),
    ])
    const pending = (kind: Kind) => (write.isPending ? write.variables[kind] : undefined)
    return (
        <div className="w-full">
            <p className="text-xs text-muted">
                Link automatically when a title, branch or message names an item's key
            </p>
            <div className="mt-1.5 flex flex-wrap gap-x-5 gap-y-1.5">
                {kinds.map(([kind, label]) => (
                    <label key={kind} className="flex items-center gap-2 text-sm">
                        <Switch
                            checked={pending(kind) ?? repo[kind]}
                            disabled={write.isPending}
                            onCheckedChange={(on) => {
                                const body: RepositoryLinkingInput = {
                                    host: repo.host,
                                    repositoryId: repo.repositoryId,
                                }
                                body[kind] = on
                                write.mutate(body)
                            }}
                        />
                        {label}
                    </label>
                ))}
            </div>
            <ErrorText error={write.error} />
        </div>
    )
}
