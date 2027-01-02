import { CardDates, CardDetails } from "../../../items/CardDetails"
import { fieldText } from "../../../items/Fields"
import { Priority } from "../../../items/Priority"
import type { Column, Item } from "../../../items/boardDisplay"
import { cardLine } from "../../liveChanges"
import { useBoard } from "../../hooks/useBoard"
import { useLongPress } from "../../hooks/useBoardSelection"
import { ChangeDot } from "./ChangeDot"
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
import { WorkflowIcon } from "@kam/ui/workflow"
import { ArrowRight } from "@kam/ui/icons"

// One look for a card on the board and a row of the list, at the same sizes as in the item panel (R18).
const looks = {
    card: cn(
        "grid grid-cols-1 items-start gap-1.5 rounded-lg border border-line bg-panel p-pad transition-[border-color,box-shadow] duration-120 ease-out hover:border-line-strong hover:shadow-raised motion-reduce:transition-none",
    ),
    row: cn(
        "flex min-h-row items-center gap-2.5 border-b border-line bg-panel px-4 py-1 hover:bg-hover max-2xl:flex-wrap",
    ),
}

/**
 * A row's title and details, in one block that wraps, so details that don't fit go on under the title's start. On a
 * phone the block has its own line, under the key and the faces, with the title over the details, which flow as one.
 */
const rowMain = cn(
    "flex min-w-0 flex-1 flex-wrap items-center gap-x-2.5 gap-y-1 max-md:basis-full max-md:gap-x-1.5 [&>button]:flex-1 [&>button]:basis-70 [&>button]:leading-snug max-md:[&>button]:basis-full max-md:[&>div]:contents",
)

/** `row` is the card's place in a list drawn in a window, which draws only the rows in view. */
export function WorkCard({ column, item, row }: { column: Column; item: Item; row?: number }) {
    const {
        data,
        view,
        layout,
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
        (item.startDate || item.dueDate) &&
        (data.canEdit ? (
            <InlineDates item={item} stateGroup={state?.stateGroup} />
        ) : (
            <CardDates item={item} stateGroup={state?.stateGroup} />
        ))
    // A card has status, key, priority and faces on top, so the priority never moves; labels and the meta with a
    // value are below. A row of the list keeps a place for the priority, so its keys line up.
    const priority =
        shows("priority") &&
        (data.canEdit ? (
            <InlinePriority item={item} />
        ) : (
            (list || item.priority !== "none") && <Priority value={item.priority} compact />
        ))
    // On a card, someone who may edit sets empty dates and labels from faint icons beside the priority.
    const unset = data.canEdit && !list
    const noDates = unset && shows("dates") && !item.startDate && !item.dueDate && (
        <InlineDates item={item} quiet={false} />
    )
    const noLabels = unset && shows("labels") && !item.labelIds.length && (
        <InlineLabels item={item} quiet={false} />
    )
    const status =
        shows("state") &&
        state &&
        (data.canEdit ? (
            <InlineStatus item={item} compact />
        ) : (
            <span className="inline-flex" title={"Status: " + state.name}>
                <WorkflowIcon {...state} size={14} />
            </span>
        ))
    const assignee =
        shows("assignee") &&
        (data.canEdit ? <InlineAssignees item={item} quiet={list} /> : <ItemFaces item={item} />)
    const lit = live.highlights.get(item.id)
    const main = (
        <>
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
                        {shows("labels") &&
                            (data.canEdit ? (
                                item.labelIds.length > 0 && <InlineLabels item={item} />
                            ) : (
                                <LabelChips item={item} />
                            ))}
                        {dates}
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
        </>
    )
    return (
        // oxlint-disable-next-line jsx-a11y/click-events-have-key-events, jsx-a11y/no-noninteractive-element-interactions -- the keyboard opens the card with its title
        <li
            {...moves.draggable(column, item)}
            {...press.handlers}
            data-item-id={item.id}
            data-card={list ? undefined : ""}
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
            // picks it instead, and so does a tap once a long press started selecting on a phone. A picker's popup
            // opens inside the card, so a choice made in it is not a click on the card.
            onClick={(e) => {
                if (
                    press.wasPress() ||
                    !e.currentTarget.contains(e.target as Node) ||
                    (e.target as HTMLElement).closest(
                        "a,button,input,label,select,[role=dialog],[role=listbox],[role=menu]",
                    )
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
                    (list ? " min-w-22 shrink-0 max-md:order-first max-md:flex-1 sm:min-w-32" : "")
                }
            >
                <SelectBox item={item} />
                {list ? priority : !selecting && status}
                <span>{projectKey + "-" + item.number}</span>
                <ChangeDot item={item} />
                {list && status}
                {item.archivedAt && " · Archived"}
                {!list && (
                    <span className="ml-auto flex items-center gap-1">
                        {noDates}
                        {noLabels}
                        {priority}
                        {assignee}
                    </span>
                )}
            </div>
            {list ? <div className={rowMain}>{main}</div> : main}
            {list && (
                <span className="flex shrink-0 items-center max-md:order-first">{assignee}</span>
            )}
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
