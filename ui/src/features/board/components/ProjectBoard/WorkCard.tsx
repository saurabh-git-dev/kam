import { CardDates, CardDetails } from "../../../items/CardDetails"
import { fieldText } from "../../../items/Fields"
import { CopyKey } from "../../../items/KeyButton"
import { Priority } from "../../../items/Priority"
import type { Column, Item } from "../../../items/boardDisplay"
import { cardLine } from "../../liveChanges"
import { useBoard } from "../../hooks/useBoard"
import { useLongPress } from "../../hooks/useBoardSelection"
import { ChangeDot } from "./ChangeDot"
import { StatusMark } from "./InlineMarks"
import { UpdateMark } from "./ColumnUpdates"
import { ItemFaces, ItemTitle, LabelChips, SelectBox, useShows } from "./CardParts"
import {
    InlineAssignees,
    InlineDates,
    InlineLabels,
    InlinePriority,
    InlineStatus,
} from "./InlinePickers"
import { Chip, cn } from "@kam/ui"
import { ArrowRight } from "@kam/ui/icons"

// One look for a card on the board and a row of the list, at the same sizes as in the item panel (R18).
const looks = {
    card: cn(
        "grid grid-cols-1 items-start gap-1.5 rounded-lg border border-line bg-panel p-pad transition-[border-color,box-shadow] duration-120 ease-out hover:border-line-strong hover:shadow-raised motion-reduce:transition-none",
    ),
    row: cn(
        "flex min-h-row items-center gap-2.5 border-b border-line bg-panel px-4 py-1 hover:bg-hover max-2xl:flex-wrap [&>button]:flex-1 max-2xl:[&>button]:basis-70 max-md:[&>button]:basis-full max-md:[&>div]:w-full",
    ),
}

/** `row` is the card's place in a list drawn in a window, which draws only the rows in view. */
export function WorkCard({ column, item, row }: { column: Column; item: Item; row?: number }) {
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
        moved,
        itemMenu,
    } = useBoard()
    const held = moved.isHeld(item.id)
    const press = useLongPress(() => data.canEdit && pick(item.id))
    const shows = useShows()
    const { states, people } = data
    const state = states.find((s) => s.id === item.stateId)
    const list = layout === "list"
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
                (list ? " shrink-0" : " ml-auto")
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
            data-item-id={item.id}
            data-row={row}
            onContextMenu={itemMenu.openAtPointer(item.id)}
            data-selected={selection?.has(item.id) || undefined}
            // Off screen, the browser skips laying out and painting the card; a long column stays cheap to change. A
            // row of a list drawn in a window is measured, so it is laid out as it is.
            className={
                (list ? looks.row : looks.card) +
                " group/card min-w-0 cursor-pointer wrap-anywhere data-selected:border-primary data-selected:bg-primary-soft [&>button]:leading-snug " +
                (row === undefined
                    ? "[contain-intrinsic-size:auto_120px] [content-visibility:auto] "
                    : "") +
                (moves.over === column.id + "/" + item.id ? "border-primary " : "") +
                (lit ? "relative " : "") +
                (moved.flashing.has(item.id) ? "animate-moved motion-reduce:animate-none " : "") +
                (held ? "border-dashed opacity-80" : "")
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
                    "flex flex-wrap items-center gap-1.5 text-sm whitespace-nowrap text-ink-faint" +
                    (list ? " min-w-22 shrink-0 sm:min-w-32" : "")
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
                        {shows("state") &&
                            state &&
                            (data.canEdit ? (
                                <InlineStatus item={item} />
                            ) : (
                                (list ||
                                    !["state", "custom"].includes(display.group) ||
                                    (column.states?.length ?? 0) > 1) && (
                                    <Chip variant="meta">
                                        <StatusMark state={state} />
                                    </Chip>
                                )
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
                                    <Chip
                                        key={field.id}
                                        variant="meta"
                                        title={field.name + ": " + text}
                                    >
                                        <span className="truncate">
                                            {field.name}: {text}
                                        </span>
                                    </Chip>
                                )
                            )
                        })}
                    </>
                }
            />
            {list && meta}
            {held && (
                <span className="flex items-center gap-1.5 text-sm font-medium text-primary-text">
                    <ArrowRight size={14} aria-hidden />
                    Moves to {moved.heldTo(item.id)} when you move on
                </span>
            )}
            {lit && (
                <>
                    <UpdateMark column={column} item={item} />
                    <span
                        className={
                            "block text-sm font-medium text-primary-text" +
                            (list ? " shrink-0" : "")
                        }
                    >
                        {cardLine(lit)}
                    </span>
                </>
            )}
        </li>
    )
}
