import type { ProjectRepository, RepositoryHost } from "@kam/api"
import { Button, Input, NativeSelect, NativeSelectOption } from "@kam/ui"
import { Check } from "@kam/ui/icons"
import { useQuery } from "@tanstack/react-query"
import { useState } from "react"
import {
    addProjectRepositoryOptions,
    projectRepositoryChoicesOptions,
} from "../../../../shared/api/hooks/codehosts"
import { useAction } from "../../../../shared/api/useAction"
import { AppLink } from "../../../../shared/components/AppLink"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { Listed, More, Steps } from "../../../settings/SettingsParts"
import { useRefresh } from "./Repositories"
import { emptyBox, listBox } from "./styles"
import { familyOf } from "../../../../providers/registry"
import { productName } from "../../../../shared/lib/product"

function useAdd(projectKey: string) {
    const refresh = useRefresh()
    return useAction(addProjectRepositoryOptions(projectKey), [], refresh)
}

/** Adding a repository in steps: the host, your own account there, then one of the repositories it can open. */
export function AddRepository({
    projectKey,
    hosts,
    have,
}: {
    projectKey: string
    hosts: RepositoryHost[]
    have: ProjectRepository[]
}) {
    const [host, setHost] = useState(hosts.length === 1 ? hosts[0].key : "")
    const chosen = hosts.find((one) => one.key === host)
    const add = useAdd(projectKey)
    return (
        <section className="grid gap-4" aria-label="Add a repository">
            <h3 className="font-semibold">Add a repository</h3>
            <Steps
                className=""
                steps={[
                    {
                        title: "Choose the code host",
                        children: (
                            <NativeSelect
                                className="max-w-sm"
                                aria-label="Code host"
                                value={host}
                                onChange={(event) => {
                                    setHost(event.target.value)
                                    add.reset()
                                }}
                            >
                                {hosts.length > 1 && (
                                    <NativeSelectOption value="">Choose a host</NativeSelectOption>
                                )}
                                {hosts.map((one) => (
                                    <NativeSelectOption key={one.key} value={one.key}>
                                        {one.name}
                                    </NativeSelectOption>
                                ))}
                            </NativeSelect>
                        ),
                    },
                    {
                        title: "Link your own account there",
                        children: chosen?.linked ? (
                            <p className="flex items-center gap-1.5 text-sm text-muted">
                                <Check size={14} className="text-emerald-600" aria-hidden />
                                Linked, so {productName} lists only what you can open at{" "}
                                {chosen.name}.
                            </p>
                        ) : (
                            <p className="text-sm">
                                {productName} lists only what your own account can open there.{" "}
                                <AppLink href="/settings/accounts">Link it</AppLink>
                            </p>
                        ),
                    },
                    {
                        title: "Choose the repository",
                        children: chosen?.linked ? (
                            <Choices
                                key={host}
                                projectKey={projectKey}
                                host={chosen}
                                have={have}
                                add={add}
                            />
                        ) : (
                            <p className="text-sm text-muted">After the two steps above.</p>
                        ),
                    },
                ]}
            />
            <ErrorText error={add.error} />
            {chosen?.linked && !familyOf(chosen.kind)?.app && (
                <More className="mt-6" title="How adding works">
                    <p className="text-sm text-muted">
                        {productName} adds a webhook to the repository with the account that the
                        workspace connected the host with, so that account must be an admin there.
                        The host must be able to reach {productName}. A repository that several
                        projects list has one webhook.
                    </p>
                </More>
            )}
        </section>
    )
}

/** The repositories of a host that the person's own account can open and the project doesn't have yet. */
function Choices({
    projectKey,
    host,
    have,
    add,
}: {
    projectKey: string
    host: RepositoryHost
    have: ProjectRepository[]
    add: ReturnType<typeof useAdd>
}) {
    const [filter, setFilter] = useState("")
    const choices = useQuery(projectRepositoryChoicesOptions(projectKey, host.key))
    const free = choices.data?.filter(
        (repo) =>
            !have.some((own) => own.host === host.key && own.repositoryId === repo.id) &&
            repo.name.toLowerCase().includes(filter.trim().toLowerCase()),
    )
    return (
        <Listed list={choices} empty={false}>
            {(found) => (
                <>
                    {found.length > 8 && (
                        <Input
                            className="max-w-sm"
                            type="search"
                            aria-label="Find a repository"
                            placeholder="Find a repository"
                            value={filter}
                            onChange={(event) => setFilter(event.target.value)}
                        />
                    )}
                    {free?.length ? (
                        <ul className={listBox + " max-h-72 overflow-auto"}>
                            {free.map((repo) => (
                                <li key={repo.id} className="flex items-center gap-3 px-4 py-2">
                                    <span className="min-w-0 flex-1 truncate">{repo.name}</span>
                                    {repo.addable ? (
                                        <Button
                                            variant="outline"
                                            size="sm"
                                            aria-label={"Add " + repo.name}
                                            disabled={add.isPending}
                                            onClick={() =>
                                                add.mutate({
                                                    host: host.key,
                                                    repositoryId: repo.id,
                                                })
                                            }
                                        >
                                            Add repository
                                        </Button>
                                    ) : (
                                        <small className="text-xs text-muted">
                                            The workspace's {host.name} account is not an admin
                                            there
                                        </small>
                                    )}
                                </li>
                            ))}
                        </ul>
                    ) : (
                        <p className={emptyBox}>
                            {filter
                                ? "No repository matches."
                                : "Your account can open no other repository there."}
                        </p>
                    )}
                </>
            )}
        </Listed>
    )
}
