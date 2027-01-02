import * as React from "react"
import { cn } from "../lib/utils"

import { Popover, PopoverContent, PopoverTrigger } from "./popover"
import { OptionList } from "./option-list"
import { useOptionList, type ListOption } from "./option-list-state"

type Anchor = React.ComponentProps<typeof PopoverContent>["anchor"]

/** A list longer than this gets a search field (R23). */
const searchFrom = 7

type PickerProps = {
    /** Names the list and becomes the search field's placeholder, such as "Status". */
    label: string
    options: ListOption[]
    /** The chosen value, or the chosen values when multiple. */
    value?: string | string[]
    /** Several values: each choice toggles one, and the list stays open until Esc (R23). */
    multiple?: boolean
    /** Runs with the chosen value; with multiple, with the value that was toggled. */
    onChange: (value: string, option: ListOption) => void
    /** The element that opens the picker, rendered as its trigger. Leave it out and pass anchor and open instead. */
    trigger?: React.ReactElement<Record<string, unknown>>
    open?: boolean
    onOpenChange?: (open: boolean) => void
    /** Where it opens when there is no trigger: an element or a point, such as the pointer's. */
    anchor?: Anchor
    side?: React.ComponentProps<typeof PopoverContent>["side"]
    align?: React.ComponentProps<typeof PopoverContent>["align"]
    /** Show the search field; by default when there are more than 7 options. */
    search?: boolean
    /** Runs as the search text changes, for a list that asks the server for what matches. */
    onSearch?: (query: string) => void
    emptyText?: string
    footer?: React.ReactNode
    /** Passed to the popup, for a picker inside another popup or a sheet. */
    container?: HTMLElement | null
    disabled?: boolean
    wide?: boolean
    /** Exactly as wide as the trigger, as under a full-width field. */
    fit?: boolean
    /** The option that is active, and scrolled to, when the list opens, such as the chosen time. */
    startAt?: string
}

/**
 * An anchored list to choose one or several values from, such as a status, a priority, assignees or labels. It opens
 * beside its trigger and flips to fit (R22); groups fold, and typing opens them all (R23).
 */
function Picker({
    label,
    options,
    value,
    multiple,
    onChange,
    trigger,
    open: openProp,
    onOpenChange,
    anchor,
    side = "bottom",
    align = "start",
    search,
    onSearch,
    emptyText,
    footer,
    container,
    disabled,
    wide,
    fit,
    startAt,
}: PickerProps) {
    const [openOwn, setOpenOwn] = React.useState(false)
    const open = openProp ?? openOwn
    const setOpen = (next: boolean) => {
        setOpenOwn(next)
        onOpenChange?.(next)
    }
    const chosen = React.useMemo(
        () => new Set(value === undefined ? [] : Array.isArray(value) ? value : [value]),
        [value],
    )
    const marked = React.useMemo(
        () => options.map((option) => ({ ...option, selected: chosen.has(option.value) })),
        [options, chosen],
    )
    const pick = (option: ListOption) => {
        if (multiple || !option.selected) onChange(option.value, option)
        if (!multiple) setOpen(false)
    }
    return (
        <Popover open={open} onOpenChange={setOpen}>
            {trigger && <PopoverTrigger disabled={disabled} render={trigger} />}
            <PopoverContent
                aria-label={label}
                anchor={anchor}
                side={side}
                align={align}
                container={container}
                initialFocus="[data-autofocus]"
                className={cn(
                    "flex flex-col gap-0 p-0 *:data-[slot=option-list]:max-h-picker-max",
                    fit ? "w-(--anchor-width)" : wide ? "w-90" : "w-68",
                )}
            >
                <PickerBody
                    label={label}
                    options={marked}
                    multiple={multiple}
                    searchable={search ?? options.length > searchFrom}
                    emptyText={emptyText}
                    footer={footer}
                    onPick={pick}
                    onSearch={onSearch}
                    startAt={startAt}
                />
            </PopoverContent>
        </Popover>
    )
}

function PickerBody({
    options,
    onPick,
    onSearch,
    startAt,
    ...props
}: Omit<React.ComponentProps<typeof OptionList>, "list"> & {
    options: ListOption[]
    onSearch?: (query: string) => void
    startAt?: string
}) {
    // Mounted only while open, so each opening starts with an empty search and every group as it was left.
    const list = useOptionList({ options, onPick, startAt })
    const search = {
        ...list,
        setQuery: (text: string) => {
            list.setQuery(text)
            onSearch?.(text)
        },
    }
    return <OptionList {...props} list={search} onPick={onPick} />
}

export { Picker, type PickerProps }
export type { ListOption } from "./option-list-state"
