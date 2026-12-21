import { CardDates, CardDetails } from "../../../items/CardDetails"
import { fieldText } from "../../../items/Fields"
import { Chip, CopyKey, Priority } from "../../../items/WorkUI"
import type { Column, Item } from "../../../items/boardDisplay"
import { cardLine } from "../../liveChanges"
import { Shimmer } from "../../Shimmer"
import { useBoard } from "../../hooks/useBoardContext"
import { useLongPress } from "../../hooks/useBoardSelection"
import { ChangeDot } from "./ChangeDot"
import { ItemFaces, ItemTitle, LabelChips, SelectBox, useShows } from "./CardParts"
import {
    InlineAssignees,
    InlineDates,
    InlineLabels,
    InlinePriority,
    InlineStatus,
} from "./InlinePickers"
import { cn } from "@kam/ui"

// The title is the button; on a phone the list puts it and the lines below on their own rows.
const looks = {
    card: cn(
        "grid grid-cols-[minmax(0,1fr)] items-start gap-2.5 rounded-[9px] border border-line bg-card p-3 shadow-[0_1px_2px_#00000007]",
    ),
    row: cn(
        "flex items-center gap-2.5 border-b border-line bg-background px-4.5 py-2.5 hover:bg-soft max-2xl:flex-wrap [&>button]:flex-1 max-[721px]:[&>button]:basis-full max-2xl:[&>button]:flex-[1_1_280px] max-[721px]:[&>div]:w-full",
    ),
}

// A custom field and its value among the labels.
const chip = cn(
    "inline-flex max-w-full items-center gap-1 rounded-md border border-line px-1.5 py-0.5 align-middle text-[11px] font-medium wrap-anywhere text-foreground [&_svg]:size-3",
)

/** One item as a card of the board, or as a row of the list. */
export function WorkCard({ column, item }: { column: Column; item: Item }) {
    const {
        data,
        view,
        layout,
        display,
        moves,
        live,
        development,
        projectKey,
        path,
        openItem,
        selecting,
        pick,
        selection,
    } = useBoard()
    const press = useLongPress(() => data.canEdit && pick(item.id))
    const shows = useShows()
    const { states, people } = data
    const state = states.find((s) => s.id === item.stateId)
    // In the list, the key has a fixed width and these go to the right end, so every title starts in one line.
    const list = layout === "list"
    // On a card the dates sit between its status and labels; in the list they stay with the people and priority.
    const dates =
        shows("dates") &&
        (data.canEdit ? (
            <InlineDates item={item} stateGroup={state?.stateGroup} />
        ) : (
            <CardDates item={item} stateGroup={state?.stateGroup} />
        ))
    const meta = (
        <span
            className={
                "flex min-w-0 items-center " +
                (data.canEdit ? "gap-1.5" : "gap-2") +
                (list ? " shrink-0 text-xs text-muted" : " ml-auto")
            }
        >
            {data.canEdit ? (
                <>
                    {list && dates}
                    {shows("assignee") && <InlineAssignees item={item} />}
                    {shows("priority") && <InlinePriority item={item} />}
                </>
            ) : (
                <>
                    {list && dates}
                    {shows("assignee") && <ItemFaces item={item} />}
                    {shows("priority") && item.priority !== "none" && (
                        <Priority value={item.priority} compact />
                    )}
                </>
            )}
        </span>
    )
    const lit = live.highlights.get(item.id)
    return (
        // oxlint-disable-next-line jsx-a11y/click-events-have-key-events, jsx-a11y/no-noninteractive-element-interactions -- the keyboard opens the card with its title
        <li
            {...moves.draggable(column, item)}
            {...press.handlers}
            data-selected={selection?.has(item.id) || undefined}
            // Off screen, the browser skips laying out and painting the card; a long column stays cheap to change.
            className={
                (list ? looks.row : looks.card) +
                " group/card min-w-0 cursor-pointer wrap-anywhere [contain-intrinsic-size:auto_120px] [content-visibility:auto] hover:border-[color-mix(in_srgb,var(--primary)_50%,var(--border))] data-selected:border-primary data-selected:bg-primary/6 [&>button]:leading-[1.55] " +
                (moves.over === column.id + "/" + item.id ? "outline outline-(--link) " : "") +
                (lit ? "relative" : "")
            }
            // A click anywhere on the card opens it, and the keyboard with the title. Ctrl/⌘ or Shift with a click
            // picks it instead, and so does a tap once a long press started selecting on a phone.
            onClick={(e) => {
                if (
                    press.wasPress() ||
                    !e.currentTarget.contains(e.target as Node) ||
                    (e.target as HTMLElement).closest("a,button,input,label,select")
                )
                    return
                const touch = selecting && matchMedia("(pointer: coarse)").matches
                if (data.canEdit && (e.ctrlKey || e.metaKey || e.shiftKey || touch)) {
                    e.preventDefault()
                    pick(item.id, e.shiftKey)
                } else openItem(item.id)
            }}
        >
            <div
                data-slot="card-id"
                className={
                    "flex flex-wrap items-center gap-1.5 text-[11px] font-medium whitespace-nowrap text-muted-foreground" +
                    (list ? " min-w-22.5 shrink-0 sm:min-w-32" : "")
                }
            >
                <SelectBox item={item} />
                <CopyKey itemKey={projectKey + "-" + item.number} />
                <ChangeDot item={item} />
                {item.archivedAt && " · Archived"}
                {!list && meta}
            </div>
            <ItemTitle column={column} item={item} />
            <CardDetails
                restricted={view.restrictedByItem.get(item.id) ?? []}
                item={item}
                items={data.items}
                byId={view.byId}
                childrenByParent={view.childrenByParent}
                links={development.isError ? [] : (development.data?.[item.id] ?? [])}
                states={states}
                projectKey={projectKey}
                shows={shows}
                url={path + "/items/" + item.id}
                openItem={openItem}
                cycle={data.cycles.find((c) => c.id === item.cycleId)}
                module={data.modules.find((m) => m.id === item.moduleId)}
                labels={
                    <>
                        {/* A row of the list, and a card in a column of several statuses, always says its status. */}
                        {/* Someone who may change it can always, from the card. */}
                        {shows("state") &&
                            state &&
                            (data.canEdit ? (
                                <InlineStatus item={item} />
                            ) : (
                                (list ||
                                    display.group !== "state" ||
                                    (column.states?.length ?? 0) > 1) && <Chip entry={state} />
                            ))}
                        {!list && dates}
                        {shows("labels") &&
                            (data.canEdit ? (
                                <InlineLabels item={item} />
                            ) : (
                                <LabelChips item={item} />
                            ))}
                        {view.shownFields.map((field) => {
                            const text = fieldText(
                                field,
                                data.fieldValues[item.id]?.[field.id],
                                people,
                            )
                            return (
                                text && (
                                    <span
                                        key={field.id}
                                        className={chip}
                                        title={field.name + ": " + text}
                                    >
                                        <span className="truncate">
                                            {field.name}: {text}
                                        </span>
                                    </span>
                                )
                            )
                        })}
                    </>
                }
            />
            {list && meta}
            {lit && (
                <>
                    <Shimmer />
                    <span
                        className={
                            "block text-xs font-medium text-accent" + (list ? " shrink-0" : "")
                        }
                    >
                        {cardLine(lit)}
                    </span>
                </>
            )}
        </li>
    )
}
