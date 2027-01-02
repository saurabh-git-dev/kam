import { useState, type ReactNode } from "react"
import { useQuery } from "@tanstack/react-query"
import { Button } from "@kam/ui"
import { Bug, ListChecks } from "@kam/ui/icons"
import { AppLink } from "../../shared/components/AppLink"
import { LoadingRows } from "../../shared/components/Loading"
import { ItemKeyLink } from "../../shared/editor/ItemReferences"
import { repositoriesOptions } from "../../shared/api/hooks/pilot"

type Kind = "cause" | "plan"
export const kindOf = (value: string | null): Kind | "" =>
    value === "cause" || value === "plan" ? value : ""

const about = {
    cause: {
        icon: Bug,
        title: "Find the cause of",
        text: "Pilot reads the item and follows the code to the lines that cause the problem. It ends with what to change.",
    },
    plan: {
        icon: ListChecks,
        title: "Make a plan for",
        text: "Pilot reads the item and the code it touches. It ends with steps for each repository, which you can add as work items.",
    },
}

/** Opening this asks no AI. */
export function Research({
    kind,
    item,
    projects,
    scope,
    off,
    busy,
    problem,
    start,
}: {
    kind: Kind
    item: string
    projects: string[] | null
    scope: ReactNode
    off: boolean
    busy: boolean
    problem?: string
    start: (body: { text: string; repositories: string[] }) => void
}) {
    const [left, setLeft] = useState<string[]>([])
    const [hint, setHint] = useState("")
    const code = useQuery({
        ...repositoriesOptions(projects),
        enabled: !off,
        staleTime: 60_000,
    })
    const { icon: Icon, title, text } = about[kind]
    const found = code.data?.repositories ?? []
    const chosen = found
        .filter((one) => !one.problem && !left.includes(one.name))
        .map((one) => one.name)
    // All projects of a person can be many, so only the ones they picked are named.
    const closed = code.data?.projects.filter((one) => !one.allowed && projects) ?? []
    return (
        <form
            className="mx-auto flex w-full max-w-xl flex-col gap-4 py-6"
            onSubmit={(event) => {
                event.preventDefault()
                start({
                    text: title + " " + item + (hint.trim() && "\n\n" + hint.trim()),
                    repositories: chosen,
                })
            }}
        >
            <div className="space-y-1">
                <h2 className="flex items-center gap-2 text-lg font-semibold">
                    <Icon size={18} className="shrink-0 text-primary-text" aria-hidden />
                    <span>
                        {title} <ItemKeyLink label={item} />
                    </span>
                </h2>
                <p className="text-sm text-ink-faint">{text}</p>
            </div>
            {off ? (
                <p className="text-sm">
                    Pilot is turned off. Someone who manages Pilot can turn it on in{" "}
                    <AppLink href="/settings/pilot">Settings</AppLink>.
                </p>
            ) : (
                <>
                    <section
                        className="rounded-lg border border-line bg-panel p-4 text-sm"
                        aria-label="Code to look at"
                    >
                        <div className="mb-2 flex flex-wrap items-center justify-between gap-2">
                            <h3 className="font-medium">Code to look at</h3>
                            {scope}
                        </div>
                        {code.isPending ? (
                            <LoadingRows label="Loading repositories" />
                        ) : code.error ? (
                            <p role="alert">{code.error.message}</p>
                        ) : (
                            <div className="space-y-2">
                                {found.map((one) => (
                                    <label key={one.name} className="flex items-start gap-2">
                                        <input
                                            type="checkbox"
                                            className="mt-1"
                                            disabled={!!one.problem}
                                            checked={chosen.includes(one.name)}
                                            onChange={(event) =>
                                                setLeft(
                                                    event.target.checked
                                                        ? left.filter((name) => name !== one.name)
                                                        : [...left, one.name],
                                                )
                                            }
                                        />
                                        <span className="min-w-0 wrap-break-word">
                                            {one.name}
                                            {one.problem && (
                                                <span className="block text-ink-faint">
                                                    {one.problem}
                                                </span>
                                            )}
                                        </span>
                                    </label>
                                ))}
                                {closed.map((one) => (
                                    <p key={one.key} className="text-ink-faint">
                                        Pilot may not read the code of {one.key}.{" "}
                                        {one.canManage
                                            ? "Allow it in the settings of the project, under Pilot."
                                            : "Someone who manages the project can allow it."}
                                    </p>
                                ))}
                                {code.data.missing && (
                                    <p className="text-ink-faint">
                                        There are repositories that you can only use with your own
                                        account.{" "}
                                        <AppLink href="/settings/connections?tab=accounts">
                                            Link it
                                        </AppLink>
                                    </p>
                                )}
                                {!found.length && !closed.length && !code.data.missing && (
                                    <p className="text-ink-faint">
                                        No repository is connected that you can open.
                                    </p>
                                )}
                                {!chosen.length && (
                                    <p>
                                        Without code, Pilot only has the work items and the wiki, so
                                        it can say much less.
                                    </p>
                                )}
                            </div>
                        )}
                    </section>
                    <label className="text-sm font-medium">
                        Anything Pilot should know
                        <textarea
                            className="mt-1 block w-full font-normal"
                            rows={3}
                            maxLength={5000}
                            placeholder={
                                kind === "cause"
                                    ? "It started after the last release…"
                                    : "Keep the old address working…"
                            }
                            value={hint}
                            onChange={(event) => setHint(event.target.value)}
                        />
                    </label>
                    {problem && <p role="alert">{problem}</p>}
                    <div className="flex flex-wrap items-center gap-3">
                        <Button type="submit" disabled={busy || code.isPending}>
                            {busy
                                ? "Starting…"
                                : kind === "cause"
                                  ? "Find the cause"
                                  : "Make the plan"}
                        </Button>
                        <p className="min-w-0 flex-1 basis-60 text-xs text-ink-faint">
                            This takes some minutes and costs more than a question. Pilot stops
                            looking at about $2. Nothing is changed until you apply it.
                        </p>
                    </div>
                </>
            )}
        </form>
    )
}
