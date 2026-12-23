import { Tooltip, TooltipContent, TooltipTrigger } from "@kam/ui"
import {
    createContext,
    useCallback,
    useContext,
    useEffect,
    useLayoutEffect,
    useMemo,
    useRef,
    useState,
    type ReactNode,
} from "react"
import { showLinked } from "../../../../shared/components/linked"
import type { Column, Item } from "../../../items/boardDisplay"
import { moreOlder } from "../../boardRequest"
import { useBoard } from "../../hooks/useBoardContext"
import { Shimmer } from "../../Shimmer"

type Target = { column: string; item: string; state: string }

// An item can be in several columns, such as one for each of its labels.
const cardKey = (column: string, item: string) => column + "/" + item

/** The server gives no more older work of one status. */
const mostOlder = 5000

const steps = Array.from({ length: 21 }, (_, i) => i / 20)

/** Half of it shows. On a phone a table's row is wider than the screen, so there half of the screen is enough. */
function onScreen({
    isIntersecting,
    intersectionRect: part,
    boundingClientRect: whole,
    rootBounds,
}: IntersectionObserverEntry) {
    const width = Math.min(whole.width, rootBounds?.width ?? whole.width)
    return isIntersecting && part.height >= whole.height / 2 && part.width >= width / 2
}

const UpdatesContext = createContext<{
    /** The marked cards on screen. */
    inView: ReadonlySet<string>
    see: (card: string, visible: boolean) => void
    /** The card a click on a column's dot goes to, until it is there. */
    target: Target | undefined
    goTo: (target: Target | undefined) => void
}>({ inView: new Set(), see: () => {}, target: undefined, goTo: () => {} })

/** Knows which cards with a new update are on screen, and loads older work down to the one a dot leads to. */
export function ColumnUpdates({ children }: { children: ReactNode }) {
    const { board, view, live, filters } = useBoard()
    const [inView, setInView] = useState<ReadonlySet<string>>(new Set())
    const [target, goTo] = useState<Target>()
    // The same function every time: the marks call it from their effects.
    const see = useCallback(
        (card: string, visible: boolean) =>
            setInView((current) => {
                if (current.has(card) === visible) return current
                const next = new Set(current)
                if (visible) next.add(card)
                else next.delete(card)
                return next
            }),
        [],
    )
    const value = useMemo(() => ({ inView, see, target, goTo }), [inView, see, target])
    const { columns, left } = view
    const { older, setOlder } = filters
    const { isFetching, isError } = board
    const loaded = columns
        .find((one) => one.id === target?.column)
        ?.items.some((item) => item.id === target?.item)
    const olderEnds = !!target && (!left[target.state] || (older[target.state] ?? 0) >= mostOlder)
    // It was read meanwhile, or there is no older work left that it could be in.
    if (
        target &&
        !isFetching &&
        (isError || !live.highlights.has(target.item) || (!loaded && olderEnds))
    )
        goTo(undefined)
    useEffect(() => {
        if (target && !loaded && !isFetching && !olderEnds) setOlder(moreOlder(older, target.state))
    }, [target, loaded, isFetching, olderEnds, older, setOlder])
    return <UpdatesContext value={value}>{children}</UpdatesContext>
}

/** Marks the card or row of an item with a new update. The parent needs `relative`. */
export function UpdateMark({ column, item }: { column: Column; item: Item }) {
    const { see, target, goTo } = useContext(UpdatesContext)
    const mark = useRef<HTMLSpanElement>(null)
    const card = cardKey(column.id, item.id)
    // It counts as seen until the browser has looked, so that no dot shows for a moment.
    useLayoutEffect(() => {
        see(card, true)
        return () => see(card, false)
    }, [card, see])
    useEffect(() => {
        const node = mark.current
        if (!node || typeof IntersectionObserver === "undefined") return
        const watch = new IntersectionObserver(
            (entries) => see(card, onScreen(entries[entries.length - 1])),
            {
                root: node.closest("[data-board-surface]"),
                // The column's heading lies over the top.
                rootMargin: "-44px 0px 0px",
                threshold: steps,
            },
        )
        watch.observe(node)
        return () => watch.disconnect()
    }, [card, see])
    const wanted = target?.column === column.id && target.item === item.id
    useEffect(() => {
        const row = mark.current?.closest<HTMLElement>("li,tr")
        const area = row?.closest<HTMLElement>("[data-board-surface]")
        if (!wanted || !row || !area) return
        showLinked(row, area)
        goTo(undefined)
    }, [wanted, goTo])
    return <Shimmer ref={mark} />
}

/** How many cards of a column must be drawn to reach the one its dot leads to. They stay drawn afterwards. */
export function useDrawnToTarget(column: Column) {
    const { target } = useContext(UpdatesContext)
    const [reached, setReached] = useState(0)
    const wanted =
        target?.column === column.id
            ? column.items.findIndex((item) => item.id === target.item) + 1
            : 0
    if (wanted > reached) setReached(wanted)
    return Math.max(wanted, reached)
}

/** A slowly pulsing dot after a column's count while an item in it has a new update and its card is out of view. */
export function ColumnDot({ column }: { column: Column }) {
    const { live, unloaded } = useBoard()
    const { inView, goTo } = useContext(UpdatesContext)
    const hidden = [
        ...column.items.filter(
            (item) => live.highlights.has(item.id) && !inView.has(cardKey(column.id, item.id)),
        ),
        ...(unloaded.find((one) => one.id === column.id)?.items ?? []),
    ]
    if (!hidden.length) return null
    const [first] = hidden
    const text =
        hidden.length === 1 ? "1 item with a new update" : hidden.length + " items with new updates"
    return (
        <Tooltip delay={250}>
            <TooltipTrigger
                render={
                    <button
                        type="button"
                        aria-label={text}
                        className="inline-grid size-5 shrink-0 cursor-pointer place-items-center rounded-full align-middle"
                        onClick={() =>
                            goTo({ column: column.id, item: first.id, state: first.stateId })
                        }
                    >
                        <span className="size-2 animate-pulse rounded-full bg-primary animation-duration-[2.5s] motion-reduce:animate-none" />
                    </button>
                }
            />
            <TooltipContent>{text}</TooltipContent>
        </Tooltip>
    )
}
