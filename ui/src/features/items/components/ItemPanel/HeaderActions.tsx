import { Button, Popover, PopoverContent, PopoverTrigger, cn } from "@kam/ui"
import {
    Archive,
    ArchiveRestore,
    Check,
    Columns2,
    Copy,
    Eye,
    EyeOff,
    PanelRight,
    SlidersHorizontal,
} from "@kam/ui/icons"
import { SnoozeControl } from "@kam/ui/workflow"
import { itemsApi } from "../../../../shared/api/hooks/items"
import { confirm } from "../../../../shared/lib/confirm"
import { Copied, useCopied } from "../../../../shared/components/Loading"
import { copy } from "../../../../shared/lib/copy"
import { ItemSummary } from "../../../pilot/Summaries"
import { usePanel } from "./context"

/** How the panel is laid out: beside the board, or split into the overview and the tabs. */
export type Layout = {
    split: boolean
    /** The window is wide enough to split. */
    canSplit: boolean
    toggleSplit: () => void
    compact: boolean
    setCompact: (compact: boolean) => void
}

// The snooze button keeps its words on a computer and shows only its icon on a phone.
const snooze = cn(
    "[&_button]:inline-flex [&_button]:items-center [&_button]:gap-1 [&_button]:text-xs max-[620px]:[&_button]:min-h-10 max-[620px]:[&_button]:min-w-10 max-[620px]:[&_button]:justify-center max-[620px]:[&_button]:gap-0 max-[620px]:[&_button]:p-1 max-[620px]:[&_button]:text-[0px] max-[359px]:[&_button]:w-8.5 max-[359px]:[&_button]:min-w-0",
)

/** Snooze, summary, watch, archive, copy the link, the layout and the display. */
export function HeaderActions({
    layout,
    copyFailed,
}: {
    layout: Layout
    copyFailed: (failed: boolean) => void
}) {
    const { detail, at, id, projectKey, canEdit, write, states, itemLink, ...work } = usePanel()
    const [copied, setCopied] = useCopied()
    const item = detail?.item
    const stateGroup = states.find((state) => state.id === item?.stateId)?.stateGroup
    const archive = (archived: boolean) =>
        write.mutate({
            run: () =>
                itemsApi.archiveItems({ key: projectKey, body: { itemIds: [id], archived } }),
        })
    async function copyLink() {
        try {
            await copy(itemLink)
            copyFailed(false)
            setCopied()
        } catch {
            copyFailed(true)
        }
    }
    return (
        <>
            {item &&
                canEdit &&
                !item.archivedAt &&
                stateGroup !== "completed" &&
                stateGroup !== "cancelled" && (
                    <div className={snooze}>
                        <SnoozeControl
                            icon
                            until={item.snoozedUntil}
                            pending={write.isPending}
                            change={(until) =>
                                write.mutate({
                                    run: () => itemsApi.snoozeItem({ ...at, body: { until } }),
                                })
                            }
                        />
                    </div>
                )}
            {item && (
                <>
                    <ItemSummary
                        workspace={work.workspace}
                        projectKey={projectKey}
                        id={id}
                        version={item.updatedAt + "/" + detail.history.length}
                        work={{
                            projectKey,
                            items: work.items,
                            states,
                            labels: work.labels,
                            people: work.people,
                            openItem: work.openItem,
                        }}
                    />
                    <Button
                        variant="ghost"
                        size="icon-sm"
                        className="aria-pressed:bg-primary/10 aria-pressed:text-(--link)"
                        aria-pressed={item.watching}
                        title={item.watching ? "Stop watching" : "Watch"}
                        aria-label={item.watching ? "Stop watching" : "Watch"}
                        disabled={write.isPending}
                        onClick={() =>
                            write.mutate({
                                run: () =>
                                    itemsApi.watchItem({
                                        ...at,
                                        body: { watching: !item.watching },
                                    }),
                            })
                        }
                    >
                        {item.watching ? (
                            <Eye className="text-accent" size={16} />
                        ) : (
                            <EyeOff size={16} />
                        )}
                    </Button>
                    {canEdit && (
                        <Button
                            variant="ghost"
                            size="icon-sm"
                            title={item.archivedAt ? "Restore" : "Archive"}
                            aria-label={item.archivedAt ? "Restore" : "Archive"}
                            disabled={write.isPending}
                            onClick={() => {
                                if (item.archivedAt) return archive(false)
                                confirm(
                                    {
                                        title: "Archive this work item?",
                                        about: "It leaves the board and lists. You can restore it later.",
                                        action: "Archive",
                                    },
                                    () => archive(true),
                                )
                            }}
                        >
                            {item.archivedAt ? <ArchiveRestore size={16} /> : <Archive size={16} />}
                        </Button>
                    )}
                </>
            )}
            <Button
                variant="ghost"
                size="icon-sm"
                aria-label="Copy item link"
                title="Copy item link"
                onClick={copyLink}
            >
                {copied ? <Check size={15} /> : <Copy size={15} />}
                <Copied show={copied} text="Link copied" />
            </Button>
            {layout.canSplit && (
                <Button
                    variant="ghost"
                    size="icon-sm"
                    title={layout.split ? "Sidebar" : "Split view"}
                    aria-label={layout.split ? "Sidebar" : "Split view"}
                    onClick={layout.toggleSplit}
                >
                    {layout.split ? <PanelRight size={15} /> : <Columns2 size={15} />}
                </Button>
            )}
            <Popover>
                <PopoverTrigger
                    render={<Button variant="ghost" size="icon-sm" />}
                    aria-label="Display"
                    title="Display"
                >
                    <SlidersHorizontal size={15} />
                </PopoverTrigger>
                <PopoverContent className="z-70 max-w-60" align="end">
                    <strong>Properties</strong>
                    <div className="flex rounded-[7px] bg-soft p-0.75 text-xs">
                        {["Compact", "Expanded"].map((v, i) => (
                            <button
                                key={v}
                                className="flex-auto rounded-[5px] p-1.25 aria-pressed:bg-canvas aria-pressed:text-(--link) aria-pressed:shadow-[0_1px_3px_#0002]"
                                aria-pressed={layout.compact === (i === 0)}
                                onClick={() => {
                                    layout.setCompact(!i)
                                    localStorage.setItem("kam.properties", v.toLowerCase())
                                }}
                            >
                                {v}
                            </button>
                        ))}
                    </div>
                </PopoverContent>
            </Popover>
        </>
    )
}
