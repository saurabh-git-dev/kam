import { Button, Input } from "@kam/ui"
import { useRouter } from "@tanstack/react-router"
import { useId } from "react"
import { ErrorText } from "../../shared/components/ErrorText"
import { LoadingResults } from "../../shared/components/LoadingPages"
import { useQuery } from "@tanstack/react-query"
import type { SearchItemsAnswer } from "@kam/api"
import { LivelyMark } from "../../shared/lively/LivelyMark"
import { SearchResults } from "./SearchResults"
import { searchOptions } from "../../shared/api/hooks/items"

const resultCount = (found: SearchItemsAnswer) => {
    const count = found.items.length + (found.pages.length ? found.pages[0].total : 0)
    return count + (found.more ? "+" : "") + (count === 1 ? " result" : " results")
}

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
            {found.data && (
                <p role="status" className="mb-4 flex items-center gap-2 text-sm text-ink-faint">
                    {found.data.items.length || found.data.pages.length ? (
                        resultCount(found.data) + " for “" + words + "”"
                    ) : (
                        <>
                            <LivelyMark
                                key={words}
                                size={24}
                                onShow={{ kind: "search-empty", mood: "shrug" }}
                            />
                            Nothing matches “{words}” in the wiki or the projects you can open.
                        </>
                    )}
                </p>
            )}
            {found.data && <SearchResults found={found.data} words={words} />}
            {found.data?.more && (
                <p className="text-sm text-ink-faint">
                    Showing the first 50. Add words to narrow it down.
                </p>
            )}
        </section>
    )
}
