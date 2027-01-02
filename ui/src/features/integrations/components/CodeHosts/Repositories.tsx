import type { CodeHostSettings } from "@kam/api"
import { Trash2 } from "@kam/ui/icons"
import { removeCodeHostRepositoryOptions } from "../../../../shared/api/hooks/codehosts"
import { confirm } from "../../../../shared/lib/confirm"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { fullText } from "../../../../shared/lib/dates"
import { count, IconAction } from "../../../settings/SettingsParts"
import { useCodeHostChange } from "../../hooks/useCodeHostAccounts"
import { productName } from "../../../../shared/lib/product"

type Repository = CodeHostSettings["repositories"][number]

const projects = (repo: Repository) =>
    repo.projects ? "In " + count(repo.projects, "project", "projects") : "In no project"

const lastMessage = (repo: Repository) =>
    repo.lastEventAt
        ? "Last message " + fullText(new Date(repo.lastEventAt))
        : "No message yet. Edit an issue there to test it."

// The repositories of a host that have a webhook. Projects choose them in their own settings. One that no
// project lists any more keeps its webhook until it is removed here.
export function Repositories({ one }: { one: CodeHostSettings }) {
    const remove = useCodeHostChange(removeCodeHostRepositoryOptions())
    return (
        <section className="grid gap-2" aria-label="Repositories">
            <h3 className="font-semibold">Repositories</h3>
            <ErrorText error={remove.error} />
            {remove.data?.hookLeft && (
                <p role="status">
                    The webhook is still at the host, because it did not let {productName} remove
                    it.
                </p>
            )}
            {one.repositories.length ? (
                <ul className="divide-y divide-line overflow-hidden rounded-xl border border-line bg-panel">
                    {one.repositories.map((repo) => (
                        <li key={repo.id} className="flex items-center gap-3 px-3 py-2">
                            <span className="min-w-0 flex-1">
                                <strong className="block truncate">{repo.name}</strong>
                                <small className="text-xs text-ink-faint">
                                    {projects(repo)} · {lastMessage(repo)}
                                </small>
                            </span>
                            {repo.projects === 0 && (
                                <IconAction
                                    variant="ghost"
                                    label={"Remove " + repo.name}
                                    disabled={remove.isPending}
                                    onClick={() =>
                                        confirm(
                                            {
                                                title: "Remove the webhook of " + repo.name + "?",
                                                about: "No project lists it. Links that exist stay.",
                                                action: "Remove",
                                                danger: true,
                                            },
                                            () =>
                                                remove.mutate({
                                                    host: one.id,
                                                    repositoryId: repo.id,
                                                }),
                                        )
                                    }
                                >
                                    <Trash2 />
                                </IconAction>
                            )}
                        </li>
                    ))}
                </ul>
            ) : (
                <p className="text-ink-faint">
                    No repository yet. Each project adds its own in its settings, under
                    Repositories.
                </p>
            )}
        </section>
    )
}
