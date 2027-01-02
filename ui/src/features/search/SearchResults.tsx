import type { SearchItemsAnswer } from "@kam/api"
import { PriorityIcon } from "@kam/ui"
import { WorkflowIcon } from "@kam/ui/workflow"
import { BookOpen } from "@kam/ui/icons"
import type { ReactNode } from "react"
import { AppLink } from "../../shared/components/AppLink"
import { ProjectTile } from "../../shared/components/ProjectTile"
import { DueDate } from "../items/DueDate"

const escape = (word: string) => word.replace(/[.*+?^${}()|[\]\\]/g, "\\$&")

/** The text with the searched words marked. */
function Marked({ text, words }: { text: string; words: string[] }) {
    if (!words.length) return text
    const parts = text.split(new RegExp("(" + words.map(escape).join("|") + ")", "gi"))
    return parts.map((part, at) =>
        at % 2 ? (
            <mark key={at} className="rounded-sm bg-primary-soft text-ink">
                {part}
            </mark>
        ) : (
            part
        ),
    )
}

/** An excerpt cut from a longer text: an ellipsis where it starts or stops mid-sentence. */
function Excerpt({ text, words, lead }: { text: string; words: string[]; lead?: ReactNode }) {
    const start = /^[\p{Lu}\d"“(]/u.test(text) ? "" : "…"
    const end = /[.!?:"”)]$/.test(text) ? "" : "…"
    return (
        <p className="mt-1 text-sm wrap-break-word text-ink-soft">
            {lead}
            {start}
            <Marked text={text} words={words} />
            {end}
        </p>
    )
}

const row = "flex gap-2 border-b border-line px-4 py-3 last:border-b-0"
const list = "rounded-xl border border-line bg-panel"

function Group({
    title,
    count,
    children,
}: {
    title: string
    count: ReactNode
    children: ReactNode
}) {
    return (
        <section aria-label={title} className="mb-8">
            <h2 className="mb-2 flex items-baseline gap-2 text-sm font-semibold">
                {title}
                <span className="font-normal text-ink-faint tabular-nums">{count}</span>
            </h2>
            <ul className={list}>{children}</ul>
        </section>
    )
}

export function SearchResults({ found, words }: { found: SearchItemsAnswer; words: string }) {
    const marks = words.split(/\s+/).filter((word) => word.length > 1 && !word.startsWith("-"))
    const pages = found.pages.length ? found.pages[0].total : 0
    return (
        <>
            {!!found.pages.length && (
                <Group title="Wiki pages" count={pages}>
                    {found.pages.map((page) => (
                        <li key={page.id} className={row}>
                            <BookOpen size={16} className="mt-0.5 shrink-0 text-ink-faint" />
                            <div className="min-w-0 flex-1">
                                <AppLink
                                    className="text-sm font-medium hover:text-primary-text hover:underline"
                                    href={"/wiki?page=" + page.id}
                                >
                                    <Marked text={page.title} words={marks} />
                                </AppLink>
                                {page.private && (
                                    <span className="ml-2 text-xs text-ink-faint">Private</span>
                                )}
                                {page.excerpt && <Excerpt text={page.excerpt} words={marks} />}
                            </div>
                        </li>
                    ))}
                </Group>
            )}
            {pages > found.pages.length && (
                <p className="-mt-6 mb-8 text-sm text-ink-faint">
                    Showing {found.pages.length} of {pages} pages.
                </p>
            )}
            {!!found.items.length && (
                <Group title="Work items" count={found.items.length + (found.more ? "+" : "")}>
                    {found.items.map((item) => (
                        <li key={item.id} className={row}>
                            <WorkflowIcon
                                icon={item.stateIcon}
                                color={item.stateColor}
                                size={16}
                                className="mt-0.5"
                            />
                            <div className="min-w-0 flex-1">
                                <AppLink
                                    className="text-sm font-medium hover:text-primary-text hover:underline"
                                    href={
                                        "/projects/" +
                                        item.projectKey +
                                        "?item=" +
                                        item.projectKey +
                                        "-" +
                                        item.number
                                    }
                                >
                                    <span className="font-normal text-ink-faint tabular-nums">
                                        {item.projectKey}-{item.number}
                                    </span>{" "}
                                    <Marked text={item.title} words={marks} />
                                </AppLink>
                                <p className="mt-1 flex flex-wrap items-center gap-x-3 gap-y-1 text-sm text-ink-faint">
                                    <span className="flex items-center gap-1.5">
                                        <ProjectTile
                                            project={{
                                                key: item.projectKey,
                                                name: item.projectName,
                                            }}
                                        />
                                        {item.projectName}
                                    </span>
                                    <span>{item.state}</span>
                                    {item.priority !== "none" && (
                                        <span className="flex items-center gap-1.5">
                                            <PriorityIcon value={item.priority} />
                                            {item.priority[0].toUpperCase() +
                                                item.priority.slice(1)}
                                        </span>
                                    )}
                                    {item.assignees && <span>{item.assignees}</span>}
                                    <DueDate dueDate={item.dueDate} stateGroup={item.stateGroup} />
                                    {item.archived && <span>Archived</span>}
                                </p>
                                {item.excerpt && (
                                    <Excerpt
                                        text={item.excerpt}
                                        words={marks}
                                        lead={
                                            item.inComment && (
                                                <span className="text-ink-faint">
                                                    In a comment:{" "}
                                                </span>
                                            )
                                        }
                                    />
                                )}
                            </div>
                        </li>
                    ))}
                </Group>
            )}
        </>
    )
}
