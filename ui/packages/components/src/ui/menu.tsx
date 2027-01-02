import * as React from "react"
import { cn } from "../lib/utils"

import { Popover, PopoverContent, PopoverTrigger } from "./popover"
import { OptionList } from "./option-list"
import { useOptionList, type ListOption } from "./option-list-state"

/** One row of a Menu: an action, or, with items, a submenu. */
type MenuEntry = Omit<ListOption, "hasSub"> & {
    onSelect?: () => void
    items?: MenuEntry[]
    /** Its items toggle, with a box each, and the submenu stays open until Esc, as for labels. */
    multiple?: boolean
    /** Choosing it leaves the menu open. */
    keepOpen?: boolean
}

type PopoverSide = React.ComponentProps<typeof PopoverContent>["side"]

type MenuProps = {
    label: string
    items: MenuEntry[]
    trigger?: React.ReactElement<Record<string, unknown>>
    open?: boolean
    onOpenChange?: (open: boolean) => void
    /** Where it opens without a trigger: an element, or a point such as the pointer's for a right-click menu. */
    anchor?: React.ComponentProps<typeof PopoverContent>["anchor"]
    side?: PopoverSide
    align?: React.ComponentProps<typeof PopoverContent>["align"]
    /** A search field that looks through the submenus too; by default when the menu has submenus or more than 7 rows. */
    search?: boolean
    footer?: React.ReactNode
    container?: HTMLElement | null
}

const searchFrom = 7
const subKey = (parent: string, child: string) => `${parent}/${child}`

function searchable(items: MenuEntry[]) {
    return items.length > searchFrom || items.some((entry) => entry.items?.length)
}

/**
 * An anchored menu of actions (R16, R22). A row with items opens a submenu beside it, with a click, Enter or the
 * right arrow; the left arrow and Esc close it again. Typing in the search field lists every match of every
 * submenu, grouped under the row it belongs to.
 */
function Menu({
    label,
    items,
    trigger,
    open: openProp,
    onOpenChange,
    anchor,
    side = "bottom",
    align = "start",
    search,
    footer,
    container,
}: MenuProps) {
    const [openOwn, setOpenOwn] = React.useState(false)
    const open = openProp ?? openOwn
    const setOpen = (next: boolean) => {
        setOpenOwn(next)
        onOpenChange?.(next)
    }
    return (
        <Popover open={open} onOpenChange={setOpen}>
            {trigger && <PopoverTrigger render={trigger} />}
            <PopoverContent
                aria-label={label}
                anchor={anchor}
                side={side}
                align={align}
                container={container}
                initialFocus="[data-autofocus]"
                className="w-68 gap-0 p-0"
            >
                <MenuPanel
                    label={label}
                    entries={items}
                    searchable={search ?? searchable(items)}
                    footer={footer}
                    close={() => setOpen(false)}
                />
            </PopoverContent>
        </Popover>
    )
}

function MenuPanel({
    label,
    entries,
    searchable: withSearch,
    multiple,
    footer,
    close,
    onBack,
}: {
    label: string
    entries: MenuEntry[]
    searchable: boolean
    multiple?: boolean
    footer?: React.ReactNode
    close: () => void
    onBack?: () => void
}) {
    const [sub, setSub] = React.useState<{ value: string; row: HTMLDivElement | null }>()
    const rowsByValue = React.useRef(new Map<string, HTMLDivElement>())
    const { shown, found, byValue } = React.useMemo(() => {
        const entryOf = new Map<string, MenuEntry>()
        const rows: ListOption[] = entries.map((entry) => {
            entryOf.set(entry.value, entry)
            return { ...entry, hasSub: !!entry.items?.length }
        })
        const matches: ListOption[] = []
        for (const entry of entries) {
            if (!entry.items?.length) {
                matches.push(entry)
                continue
            }
            for (const child of entry.items) {
                const value = subKey(entry.value, child.value)
                entryOf.set(value, { ...child, keepOpen: child.keepOpen ?? entry.multiple })
                matches.push({ ...child, value, group: entry.label })
            }
        }
        return { shown: rows, found: matches, byValue: entryOf }
    }, [entries])

    const openSub = (value: string) =>
        setSub({ value, row: rowsByValue.current.get(value) ?? null })
    const pick = (option: ListOption) => {
        const entry = byValue.get(option.value)
        if (!entry) return
        if (entry.items?.length) return openSub(entry.value)
        entry.onSelect?.()
        if (!entry.keepOpen) close()
    }
    const list = useOptionList({
        options: shown,
        searchOptions: found,
        onPick: pick,
        onOpenSub: (option) => openSub(option.value),
        onBack,
    })
    const open = sub && byValue.get(sub.value)
    return (
        <>
            <OptionList
                label={label}
                list={list}
                searchable={withSearch}
                multiple={multiple}
                footer={footer}
                onPick={pick}
                rowRef={(value, el) => {
                    if (el) rowsByValue.current.set(value, el)
                    else rowsByValue.current.delete(value)
                }}
            />
            {sub && open?.items && (
                <Popover open onOpenChange={(next) => !next && setSub(undefined)}>
                    <PopoverContent
                        aria-label={open.label}
                        anchor={sub.row}
                        side="inline-end"
                        align="start"
                        sideOffset={4}
                        alignOffset={-4}
                        initialFocus="[data-autofocus]"
                        className={cn(
                            "gap-0 p-0",
                            open.items.length > searchFrom ? "w-68" : "w-56",
                        )}
                    >
                        <MenuPanel
                            label={open.label}
                            entries={open.items}
                            multiple={open.multiple}
                            searchable={open.items.length > searchFrom}
                            close={close}
                            onBack={() => setSub(undefined)}
                        />
                    </PopoverContent>
                </Popover>
            )}
        </>
    )
}

/** Opens a Menu where the person right-clicks its child, in place of the browser's menu. */
function ContextMenu({
    children,
    ...menu
}: Omit<MenuProps, "trigger" | "anchor" | "open" | "onOpenChange"> & {
    children: React.ReactElement<{ onContextMenu?: (event: React.MouseEvent) => void }>
}) {
    const [point, setPoint] = React.useState<{ x: number; y: number }>()
    const child = React.cloneElement(children, {
        onContextMenu: (event: React.MouseEvent) => {
            children.props.onContextMenu?.(event)
            event.preventDefault()
            setPoint({ x: event.clientX, y: event.clientY })
        },
    })
    return (
        <>
            {child}
            <Menu
                {...menu}
                anchor={point}
                open={!!point}
                onOpenChange={(next) => !next && setPoint(undefined)}
            />
        </>
    )
}

export { ContextMenu, Menu, type MenuEntry, type MenuProps }
