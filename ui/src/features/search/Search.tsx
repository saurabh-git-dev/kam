import { Button, Input } from "@kam/ui"
import { useRouter } from "@tanstack/react-router"
import { useId } from "react"
import { ErrorText } from "../../shared/components/ErrorText"
import { LoadingResults } from "../../shared/components/LoadingPages"
import { AppLink } from "../../shared/components/AppLink"
import { useQuery } from "@tanstack/react-query"
import { DueDate } from "../items/DueDate"
import { searchOptions } from "../../shared/api/hooks/items"

export function Search({ workspace }: { workspace: string }) {
    const router = useRouter()
    const words = new URLSearchParams(location.search).get("q")?.trim() ?? ""
    const found = useQuery({ ...searchOptions(workspace, words), enabled: words !== "" })
    const field = useId()
    return (
        <section>
            <form
                key={words}
                onSubmit={(e) => {
                    e.preventDefault()
                    router.history.push(
                        location.pathname +
                            "?" +
                            new URLSearchParams({
                                q: String(new FormData(e.currentTarget).get("q")),
                            }),
                    )
                }}
                method="get"
                className="mb-6 flex items-end gap-2"
            >
                <div className="grow">
                    <label htmlFor={field}>Search projects and the wiki</label>
                    <Input
                        id={field}
                        type="search"
                        name="q"
                        defaultValue={words}
                        maxLength={200}
                        required
                        autoFocus={!words}
                        placeholder="Words, a title or a key like ATL-42"
                    />
                </div>
                <Button type="submit">Search</Button>
            </form>
            {words && found.isPending && <LoadingResults />}
            <ErrorText error={found.error} />
            {found.data && !found.data.items.length && !found.data.pages.length && (
                <p role="status">
                    Nothing matches “{words}” in the wiki or the projects you can open.
                </p>
            )}
            {!!found.data?.pages.length && (
                <div className="mb-8">
                    <h2 className="font-semibold">Wiki pages</h2>
                    <ul>
                        {found.data.pages.map((page) => (
                            <li key={page.id} className="border-b border-line py-3">
                                <AppLink
                                    className="font-medium hover:underline"
                                    href={"/wiki?page=" + page.id}
                                >
                                    {page.title}
                                </AppLink>
                                {page.private && (
                                    <small className="ml-2 text-ink-faint">Private</small>
                                )}
                                {page.excerpt && (
                                    <p className="mt-1 text-sm wrap-break-word">{page.excerpt}</p>
                                )}
                            </li>
                        ))}
                    </ul>
                    {found.data.pages[0].total > found.data.pages.length && (
                        <p className="mt-2 text-sm text-ink-faint">
                            Showing {found.data.pages.length} of {found.data.pages[0].total} pages.
                        </p>
                    )}
                </div>
            )}
            {!!found.data?.items.length && !!found.data.pages.length && (
                <h2 className="font-semibold">Work items</h2>
            )}
            <ul className="rounded-xl border border-line bg-panel">
                {found.data?.items.map((item) => (
                    <li key={item.id} className="border-b border-line px-4.5 py-3 last:border-b-0">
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
                            {item.projectKey}-{item.number} · {item.title}
                        </AppLink>
                        <p className="mt-1 text-sm text-ink-faint">
                            {[
                                item.projectName,
                                item.state,
                                item.priority === "none" ? "" : item.priority,
                                item.assignees,
                                item.archived ? "Archived" : "",
                            ]
                                .filter(Boolean)
                                .join(" · ")}
                            {item.dueDate && (
                                <>
                                    {" "}
                                    ·{" "}
                                    <DueDate dueDate={item.dueDate} stateGroup={item.stateGroup} />
                                </>
                            )}
                        </p>
                        {item.excerpt && (
                            <p className="mt-1 text-sm wrap-break-word">
                                {item.inComment && (
                                    <span className="text-ink-faint">In a comment: </span>
                                )}
                                {item.excerpt}
                            </p>
                        )}
                    </li>
                ))}
            </ul>
            {found.data?.more && (
                <p className="mt-4 text-ink-faint">
                    Showing the first 50. Add words to narrow it down.
                </p>
            )}
        </section>
    )
}
