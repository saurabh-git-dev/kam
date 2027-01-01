import { Code, FileText, Hash, History, MessageSquare, Network } from "@kam/ui/icons"
import { useQuery } from "@tanstack/react-query"
import { feedLook } from "./styles"
import { useState, type ReactNode } from "react"
import { codeHost, conversationService } from "../../../../providers/registry"
import { listItemDiscussionsOptions } from "../../../../shared/api/hooks/discussions"
import type { Mark } from "../../../../shared/components/PlatformMarks"
import { useItemPanelLinks } from "../../hooks/useItemPanelLinks"
import { useDevelopment } from "../Development/useDevelopment"
import { usePanel, type ItemTab } from "./context"
import { TabMarks } from "./TabMarks"

const tabIcons: Record<ItemTab, typeof FileText> = {
    Overview: FileText,
    Comments: MessageSquare,
    Activities: History,
    Relations: Network,
    Development: Code,
    Discussions: Hash,
}

/** The marks of the kinds that the registry knows, each once. */
function marksOf(kinds: string[], find: (kind: string) => { Mark: Mark } | undefined) {
    return [...new Set(kinds)].flatMap((kind) => find(kind)?.Mark ?? [])
}

/**
 * What the two tabs of outside services show in place of a name: the marks of the code hosts and of the chat
 * services that are connected. Discussions is left out of the tabs while no chat service is connected.
 */
function useServiceTabs(url: string) {
    const hosts = useDevelopment(url).data?.hosts ?? []
    const discussions = useQuery({ ...listItemDiscussionsOptions(url), retry: false }).data
    return {
        marks: {
            Development: marksOf(
                hosts.filter((one) => one.status !== "unavailable").map((one) => one.kind),
                codeHost,
            ),
            Discussions: marksOf(discussions?.connected ?? [], conversationService),
        } as Partial<Record<ItemTab, Mark[]>>,
        places: discussions?.places.length,
        chat: !!discussions?.connected.length,
    }
}

export function tabId(name: ItemTab) {
    return "item-tab-" + name.replaceAll(" ", "-")
}

export function TabList({ split }: { split: boolean }) {
    const { url, current, setTab, detail, restrictedRefs } = usePanel()
    const { parent, children } = useItemPanelLinks()
    const services = useServiceTabs(url)
    const tabs = (Object.keys(tabIcons) as ItemTab[]).filter(
        (name) =>
            (!split || name !== "Overview") &&
            (name !== "Discussions" || services.chat || current === name),
    )
    const counts: Partial<Record<ItemTab, number>> = {
        Comments: detail?.counts.comments,
        Relations:
            (parent ? 1 : 0) +
            restrictedRefs.length +
            children.length +
            (detail?.relations.length ?? 0),
        Discussions: services.places ?? detail?.counts.discussions,
    }
    return (
        <div
            className="@container row-1 flex flex-none scrollbar-thin items-center gap-0.5 overflow-x-auto border-b border-line px-2.5"
            role="tablist"
            aria-label="Work item sections"
        >
            {tabs.map((name, index) => {
                const Icon = tabIcons[name]
                const selected = name === current
                const count = counts[name]
                const marks = services.marks[name]
                return (
                    <button
                        key={name}
                        role="tab"
                        id={tabId(name)}
                        aria-selected={selected}
                        aria-controls={"panel-" + tabId(name)}
                        aria-label={name}
                        title={name}
                        tabIndex={selected ? 0 : -1}
                        className="group/tab flex h-10 min-w-8.5 flex-none items-center justify-center gap-1.25 border-b-2 border-transparent px-1.75 font-[550] whitespace-nowrap text-muted-foreground hover:bg-muted hover:text-foreground focus-visible:outline-offset-[-3px] aria-selected:border-primary aria-selected:text-foreground max-[721px]:text-xs max-[620px]:h-11! max-[620px]:flex-[1_0_auto]! @max-[319px]:min-w-7.25 @max-[319px]:gap-0.75 @max-[319px]:px-1"
                        onClick={() => setTab(name)}
                        onKeyDown={(e) => {
                            const next = (
                                {
                                    ArrowRight: index + 1,
                                    ArrowLeft: index - 1,
                                    Home: 0,
                                    End: tabs.length - 1,
                                } as Record<string, number>
                            )[e.key]
                            if (next === undefined) return
                            e.preventDefault()
                            const target = tabs[(next + tabs.length) % tabs.length]
                            setTab(target)
                            document.getElementById(tabId(target))?.focus()
                        }}
                    >
                        {marks?.length ? <TabMarks marks={marks} /> : <Icon size={15} />}
                        {/* The tabs of outside services show marks only; their name is the tooltip. */}
                        {!(name in services.marks) && (
                            <span
                                className={
                                    "hidden group-aria-selected/tab:inline @min-[660px]:inline" +
                                    (index < 2 ? " @min-[440px]:inline" : "") +
                                    (split ? " @min-[600px]:inline!" : "")
                                }
                            >
                                {name}
                            </span>
                        )}
                        {count !== undefined && (count > 0 || name === "Comments") && (
                            <span className="rounded-sm bg-muted px-1 text-[11px] @max-[319px]:group-aria-[selected=false]/tab:hidden">
                                {count}
                            </span>
                        )}
                    </button>
                )
            })}
        </div>
    )
}

/** A tab that is drawn on its first visit and then kept, so changing tabs keeps partially completed forms. */
export function ItemTabPanel({
    name,
    selected,
    children,
}: {
    name: ItemTab
    selected: boolean
    children: ReactNode
}) {
    const [visited, setVisited] = useState(false)
    if (selected && !visited) setVisited(true)
    return (
        <div
            className={feedLook}
            tabIndex={-1}
            role="tabpanel"
            id={"panel-" + tabId(name)}
            aria-labelledby={tabId(name)}
            hidden={!selected}
        >
            {name !== "Development" && name !== "Discussions" && (
                <h3 className="mb-3 font-semibold">{name}</h3>
            )}
            {(selected || visited) && children}
        </div>
    )
}
