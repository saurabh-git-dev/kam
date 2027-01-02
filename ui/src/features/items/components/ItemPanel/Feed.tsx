import { Tabs, TabsContent, TabsList, TabsTrigger } from "@kam/ui"
import type { RefObject } from "react"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { feedFilters, type FeedFilter } from "../../feedFilters"
import { usePanel } from "./context"
import { DescriptionPost } from "./DescriptionPost"
import { FeedList } from "./FeedList"
import { feedLook } from "./styles"

const about: Record<FeedFilter, string> = {
    Activity: "Comments and changes, without reactions, watching, reminders and snoozes",
    Comments: "Comments and replies",
    Code: "Branches, commits, pull requests and issues",
    Slack: "Comments and changes that came from a chat service",
    All: "Everything, with reactions, watching, reminders and snoozes",
}

/** The main column's scroll: the description as the first post, then the filters and the feed, newest at the end. */
export function Feed({ feed }: { feed: RefObject<HTMLDivElement | null> }) {
    const { filter, setFilter, history } = usePanel()
    return (
        <div className={feedLook} ref={feed} tabIndex={-1} data-item-feed>
            <DescriptionPost />
            <Tabs value={filter} onValueChange={(value) => setFilter(value as FeedFilter)}>
                <TabsList variant="line" aria-label="Show in the feed" className="mb-3">
                    {feedFilters.map((name) => (
                        <TabsTrigger key={name} value={name} title={about[name]}>
                            {name}
                        </TabsTrigger>
                    ))}
                </TabsList>
                <TabsContent value={filter}>
                    {history.reading.pending && (
                        <p className="mb-4 text-xs text-ink-faint">Loading the feed…</p>
                    )}
                    <ErrorText error={history.reading.error} />
                    <ol>
                        <FeedList feed={feed} />
                    </ol>
                </TabsContent>
            </Tabs>
        </div>
    )
}
