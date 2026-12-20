import type { ProjectRepository } from "@kam/api"
import { Button } from "@kam/ui"
import { useQuery, useQueryClient } from "@tanstack/react-query"
import {
    codeHostKeys,
    projectRepositoriesOptions,
    removeProjectRepositoryOptions,
} from "../../../../shared/api/hooks/codehosts"
import { useAction } from "../../../../shared/api/useAction"
import { confirm } from "../../../../shared/lib/confirm"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { fullText } from "../../../../shared/lib/dates"
import { Listed, Section } from "../../../settings/SettingsParts"
import { AddRepository } from "./AddRepository"
import { RepositoryLinking } from "./RepositoryLinking"
import { emptyBox, listBox } from "./styles"
import { productName } from "../../../../shared/lib/product"

// The repositories of one project, from every code host (ATL-229). They decide where its work items get links to
// branches, pull requests and issues, which merges can complete them, and what Pilot reads for it.

const states: Record<ProjectRepository["state"], string> = {
    connected: "Connected",
    earlier_installation: "Waiting for the new GitHub App installation",
    not_installed: "The GitHub App is not installed",
    unreachable: "The GitHub App can't reach it",
}

/** What a change of the repositories reads again: the code hosts, and the development links of items. */
export function useRefresh() {
    const client = useQueryClient()
    return () =>
        Promise.all([
            client.invalidateQueries({ queryKey: codeHostKeys.all }),
            client.invalidateQueries({ queryKey: ["development"] }),
        ])
}

/** The project's repositories and their state first, then the steps to add one. */
export function Repositories({ projectKey }: { projectKey: string }) {
    const list = useQuery(projectRepositoriesOptions(projectKey))
    const refresh = useRefresh()
    const remove = useAction(removeProjectRepositoryOptions(projectKey), [], refresh)
    const repositories = list.data?.repositories ?? []
    return (
        <Section
            title="Repositories"
            about="Work items of this project link to branches, pull requests and issues of these repositories. Merges there can complete them, and Pilot reads their code for this project."
        >
            <div className="grid max-w-3xl gap-6">
                <Listed list={list} empty={false}>
                    {(data) => {
                        if (!repositories.length)
                            return (
                                <p className={emptyBox}>
                                    {data.hosts.length
                                        ? "No repository yet. Add one below."
                                        : "No code host is connected to this workspace yet. An admin of the workspace connects one under Integrations."}
                                </p>
                            )
                        return (
                            <ul className={listBox}>
                                {repositories.map((repo) => {
                                    const name = repo.hidden ? "this repository" : repo.name
                                    return (
                                        <li
                                            key={repo.host + "/" + repo.repositoryId}
                                            className="flex flex-wrap items-center gap-3 px-4 py-2.5"
                                        >
                                            <span className="min-w-0 flex-1">
                                                <strong className="block truncate font-semibold">
                                                    {repo.hidden
                                                        ? "A repository you can't open"
                                                        : repo.name}
                                                </strong>
                                                <small
                                                    className={
                                                        "text-xs " +
                                                        (repo.state === "connected"
                                                            ? "text-muted"
                                                            : "text-red-600 dark:text-red-400")
                                                    }
                                                >
                                                    {repo.hostName} · {states[repo.state]}
                                                    {repo.unreachableAt &&
                                                        " since " + fullText(repo.unreachableAt)}
                                                </small>
                                            </span>
                                            <Button
                                                variant="outline"
                                                size="sm"
                                                aria-label={
                                                    "Remove " +
                                                    (repo.hidden
                                                        ? "the hidden repository"
                                                        : repo.name)
                                                }
                                                disabled={remove.isPending}
                                                onClick={() =>
                                                    confirm(
                                                        {
                                                            title:
                                                                "Remove " +
                                                                name +
                                                                " from the project?",
                                                            about: "New branches, pull requests and issues there no longer link to this project's items, and Pilot stops reading it here. Links that exist stay.",
                                                            action: "Remove",
                                                            danger: true,
                                                        },
                                                        () =>
                                                            remove.mutate({
                                                                host: repo.host,
                                                                repositoryId: repo.repositoryId,
                                                            }),
                                                    )
                                                }
                                            >
                                                Remove
                                            </Button>
                                            {repo.state === "connected" && (
                                                <RepositoryLinking
                                                    projectKey={projectKey}
                                                    repo={repo}
                                                />
                                            )}
                                        </li>
                                    )
                                })}
                            </ul>
                        )
                    }}
                </Listed>
                <ErrorText error={remove.error} />
                {remove.data?.hookLeft && (
                    <p role="status">
                        The webhook is still at the host, because it did not let {productName}{" "}
                        remove it.
                    </p>
                )}
                {!!list.data?.hosts.length && (
                    <AddRepository
                        projectKey={projectKey}
                        hosts={list.data.hosts}
                        have={repositories}
                    />
                )}
            </div>
        </Section>
    )
}
