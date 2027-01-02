import { Button, Checkbox, Chip, Spinner } from "@kam/ui"
import { Faces } from "../../../../shared/components/People"
import { fullText } from "../../../../shared/lib/dates"
import type { Column, Item, Label, Property } from "../../../items/boardDisplay"
import { olderLeft, showOlder } from "../../boardRequest"
import { useBoard } from "../../hooks/useBoard"

export function useShows() {
    const { display } = useBoard()
    return (property: Property) => !display.hidden.includes(property)
}

export function ItemFaces({ item }: { item: Item }) {
    const { people } = useBoard().data
    return (
        <Faces
            people={item.assigneeIds.flatMap(
                (id) => people.find((person) => person.id === id) ?? [],
            )}
        />
    )
}

/** A label is the one pill on a card, a row and a cell (R19): its colour as a dot, its name beside it. */
/** `plain` leaves out the pill's own tooltip, where a picker around it has one. */
export function LabelPill({
    label,
    plain,
}: {
    label: Pick<Label, "name" | "color">
    plain?: boolean
}) {
    return (
        <Chip variant="label" title={plain ? undefined : label.name} tint={label.color}>
            <span className="size-2 shrink-0 rounded-full" style={{ background: label.color }} />
            <span className="max-w-28 truncate">{label.name}</span>
        </Chip>
    )
}

/** The labels of an item, or the first `most` of them. */
export function LabelChips({ item, most }: { item: Item; most?: number }) {
    const { labels } = useBoard().data
    return labels
        .filter((label) => item.labelIds.includes(label.id))
        .slice(0, most)
        .map((label) => <LabelPill key={label.id} label={label} />)
}

export function SelectBox({ item }: { item: Item }) {
    const { data, selection, selecting, pick, write, projectKey } = useBoard()
    if (!data.canEdit) return null
    return (
        <Checkbox
            // A card shows its box only while selecting, in the status icon's place, as the playground does, and to
            // the keyboard; a row keeps the box's place and shows it on hover.
            className={
                selecting
                    ? undefined
                    : "opacity-0 group-hover/card:opacity-100 focus-visible:opacity-100 in-data-card:sr-only in-data-card:focus-visible:not-sr-only pointer-coarse:hidden"
            }
            aria-label={"Select " + projectKey + "-" + item.number}
            checked={!!selection?.has(item.id)}
            disabled={write.isPending}
            onClick={(event) => pick(item.id, event.shiftKey)}
        />
    )
}

export function ItemTitle({ column, item }: { column: Column; item: Item }) {
    const { openItem, moves, display, data, view } = useBoard()
    return (
        <button
            className="line-clamp-3 text-left font-medium hover:underline in-[td]:block in-[td]:w-full in-[td]:truncate"
            onClick={() => openItem(item.id)}
            onKeyDown={(event) => moves.nudge(event, column, item)}
            aria-keyshortcuts={
                display.sort === "manual" && data.canEdit ? "Alt+ArrowUp Alt+ArrowDown" : undefined
            }
        >
            {item.title}
            {view.isSnoozed(item) && (
                <small className="block text-sm font-normal text-ink-faint">
                    Snoozed until {fullText(item.snoozedUntil!)}
                </small>
            )}
        </button>
    )
}

export function useColumnOlder() {
    const { left } = useBoard().view
    return (column: Column) =>
        column.states
            ? olderLeft(
                  left,
                  column.states.map((s) => s.id),
              )
            : 0
}

export function OlderButton({ stateIds, name = "" }: { stateIds: string[]; name?: string }) {
    const { board, view, filters } = useBoard()
    const n = olderLeft(view.left, stateIds)
    if (!n) return null
    return (
        <Button
            size="sm"
            variant="outline"
            // A button under the last card, at the cards' gap, not a bar across the column.
            className="mx-auto mt-2 flex"
            disabled={board.isFetching}
            onClick={() => filters.setOlder((current) => showOlder(current, view.left, stateIds))}
        >
            {board.isFetching && <Spinner aria-hidden />}
            {board.isFetching
                ? "Loading…"
                : "Show older" + (name ? " " + name : "") + " (" + n.toLocaleString() + ")"}
        </Button>
    )
}
