import * as React from "react"
import { cn } from "../lib/utils"
import { CheckIcon, ChevronDownIcon, ChevronRightIcon, SearchIcon } from "lucide-react"

import { Kbd } from "./kbd"
import type { ListOption, OptionListState } from "./option-list-state"

const rowLook =
    "flex h-ctl w-full cursor-default items-center gap-2 rounded-md px-2 text-left text-sm text-ink outline-none select-none [&_svg]:pointer-events-none [&_svg]:shrink-0 [&_svg:not([class*='size-'])]:size-4"

function OptionRow({
    id,
    option,
    active,
    multiple,
    onPick,
    onHover,
    rowRef,
}: {
    id: string
    option: ListOption
    active: boolean
    multiple?: boolean
    onPick: () => void
    onHover: () => void
    rowRef?: (el: HTMLDivElement | null) => void
}) {
    return (
        // The list's own keys move and choose, through aria-activedescendant; a row never takes focus.
        // oxlint-disable-next-line jsx-a11y/click-events-have-key-events, jsx-a11y/interactive-supports-focus
        <div
            id={id}
            ref={rowRef}
            role="option"
            aria-selected={!!option.selected}
            aria-disabled={option.disabled || undefined}
            data-active={active || undefined}
            data-value={option.value}
            className={cn(
                rowLook,
                option.description && "h-auto min-h-ctl items-start py-1.5 [&>svg]:mt-0.5",
                "aria-disabled:pointer-events-none aria-disabled:opacity-50 data-active:bg-hover",
                option.danger && "text-bad",
            )}
            onMouseMove={onHover}
            onClick={() => !option.disabled && onPick()}
        >
            {multiple && (
                <span
                    aria-hidden
                    className={cn(
                        "grid size-4 place-items-center rounded-sm border border-line-strong",
                        option.selected && "border-primary bg-primary text-primary-ink",
                    )}
                >
                    {option.selected && <CheckIcon className="size-3" />}
                </span>
            )}
            {option.icon}
            {option.description ? (
                <span className="grid min-w-0 flex-1 gap-0.5">
                    <span title={option.label} className="truncate">
                        {option.label}
                    </span>
                    <span className="text-xs text-ink-faint">{option.description}</span>
                </span>
            ) : (
                <span title={option.label} className="min-w-0 flex-1 truncate">
                    {option.label}
                </span>
            )}
            {option.hint && <span className="shrink-0 text-xs text-ink-faint">{option.hint}</span>}
            {option.shortcut && <Kbd>{option.shortcut}</Kbd>}
            {!multiple && option.selected && <CheckIcon className="text-primary-text" />}
            {option.hasSub && <ChevronRightIcon className="text-ink-faint" />}
        </div>
    )
}

/**
 * Scrolls only the list, never the page, which must not move while the popup is still being placed. `middle` puts the
 * row in the middle, as on opening; otherwise the list moves only as far as it must.
 */
function scrollTo(box: HTMLElement, row: HTMLElement, middle: boolean) {
    const at = row.getBoundingClientRect()
    const view = box.getBoundingClientRect()
    if (middle) box.scrollTop += at.top - view.top - (view.height - at.height) / 2
    else if (at.top < view.top) box.scrollTop -= view.top - at.top
    else if (at.bottom > view.bottom) box.scrollTop += at.bottom - view.bottom
}

/**
 * The body of a Picker or a Menu: an optional search field, then the rows. Focus stays in the search field (or in the
 * list when there is none) and the active row is named by aria-activedescendant, so typing always filters.
 */
export function OptionList({
    label,
    list,
    searchable,
    multiple,
    emptyText = "No matches",
    onPick,
    rowRef,
    footer,
}: {
    label: string
    list: OptionListState
    searchable: boolean
    multiple?: boolean
    emptyText?: string
    onPick: (option: ListOption) => void
    rowRef?: (value: string, el: HTMLDivElement | null) => void
    footer?: React.ReactNode
}) {
    const prefix = React.useId()
    const listRef = React.useRef<HTMLDivElement>(null)
    const activeId = list.active >= 0 ? `${prefix}-${list.active}` : undefined

    const opened = React.useRef(false)
    React.useEffect(() => {
        const row = activeId && document.getElementById(activeId)
        const box = listRef.current
        if (!row || !box) return
        if (opened.current) return scrollTo(box, row, false)
        opened.current = true
        scrollTo(box, row, true)
        if (typeof ResizeObserver === "undefined") return
        // The popup takes its height once it is placed; until the active row moves, it stays in the middle.
        const sizes = new ResizeObserver(() => scrollTo(box, row, true))
        sizes.observe(box)
        const settled = setTimeout(() => sizes.disconnect(), 500)
        return () => {
            clearTimeout(settled)
            sizes.disconnect()
        }
    }, [activeId])

    const keyProps = {
        "aria-activedescendant": activeId,
        "aria-controls": `${prefix}-list`,
        onKeyDown: list.onKeyDown,
    }
    return (
        <div data-slot="option-list" className="flex min-h-0 flex-col">
            {searchable && (
                <label className="flex h-9 shrink-0 items-center gap-2 border-b border-line px-3 text-ink-faint">
                    <SearchIcon aria-hidden className="size-3.5" />
                    <input
                        {...keyProps}
                        data-autofocus
                        role="combobox"
                        aria-controls={keyProps["aria-controls"]}
                        aria-expanded
                        aria-label={label}
                        placeholder={`${label}…`}
                        autoComplete="off"
                        value={list.query}
                        onChange={(event) => list.setQuery(event.target.value)}
                        className="m-0 h-full min-w-0 flex-1 rounded-none border-0 bg-transparent px-0 text-sm text-ink shadow-none outline-none placeholder:text-ink-faint focus-visible:shadow-none"
                    />
                </label>
            )}
            <div
                {...(searchable ? {} : { ...keyProps, tabIndex: 0, "data-autofocus": true })}
                ref={listRef}
                id={`${prefix}-list`}
                role="listbox"
                aria-label={label}
                aria-multiselectable={multiple || undefined}
                className="slim-scrollbar min-h-0 overflow-y-auto p-1 outline-none"
            >
                {list.rows.map((row, n) =>
                    row.kind === "head" ? (
                        <div
                            key={`head-${row.group}`}
                            role="presentation"
                            className={cn(
                                "mt-0.5 flex h-7 cursor-default items-center gap-1.5 px-2 text-xs font-medium text-ink-faint select-none",
                                row.foldable && "hover:text-ink-soft",
                            )}
                            onClick={row.foldable ? () => list.toggleFold(row.group) : undefined}
                        >
                            {row.foldable && (
                                <ChevronDownIcon
                                    aria-hidden
                                    className={cn(
                                        "size-3 transition-transform duration-120",
                                        row.folded && "-rotate-90",
                                    )}
                                />
                            )}
                            {row.group}
                            {row.folded && (
                                <span className="ml-auto tabular-nums">{row.count}</span>
                            )}
                        </div>
                    ) : (
                        <OptionRow
                            key={row.option.value}
                            id={`${prefix}-${n}`}
                            option={row.option}
                            active={n === list.active}
                            multiple={multiple}
                            onHover={() => list.setActiveValue(row.option.value)}
                            onPick={() => onPick(row.option)}
                            rowRef={rowRef && ((el) => rowRef(row.option.value, el))}
                        />
                    ),
                )}
                {!list.rows.length && (
                    <p className="px-2 py-3 text-center text-sm text-ink-faint">{emptyText}</p>
                )}
            </div>
            {footer && (
                <div className="flex shrink-0 items-center gap-1.5 border-t border-line px-3 py-1.5 text-xs text-ink-faint">
                    {footer}
                </div>
            )}
        </div>
    )
}
