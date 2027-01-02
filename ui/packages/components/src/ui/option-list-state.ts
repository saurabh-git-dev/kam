import * as React from "react"

/** One choice in a Picker or a Menu. group: the heading it is listed under; rows of one group are kept together. */
export type ListOption = {
    value: string
    label: string
    icon?: React.ReactNode
    /** Quiet text at the right end, such as a count or a role. */
    hint?: React.ReactNode
    /** One line under the label that says what the choice does. The row grows to two lines. */
    description?: React.ReactNode
    shortcut?: string
    group?: string
    /** More words the search matches, besides the label and the group. */
    keywords?: string
    disabled?: boolean
    danger?: boolean
    selected?: boolean
    /** The row opens a submenu: a chevron at its end, and the right arrow opens it. */
    hasSub?: boolean
}

export type ListRow =
    | { kind: "head"; group: string; count: number; foldable: boolean; folded: boolean }
    | { kind: "option"; option: ListOption }

const matches = (option: ListOption, query: string) =>
    `${option.label} ${option.group ?? ""} ${option.keywords ?? ""}`.toLowerCase().includes(query)

/**
 * The rows a list shows: the options that match the search, kept in their groups with a heading row above each when
 * there is more than one group. Groups of a list longer than 7 fold: a folded group shows only its heading and how many
 * it holds; a search opens every group.
 */
export function listRows(options: ListOption[], query: string, folded: ReadonlySet<string>) {
    const q = query.trim().toLowerCase()
    const foldable = options.length > 7
    const shown = q ? options.filter((option) => matches(option, q)) : options
    const groups: string[] = []
    for (const option of shown) {
        const group = option.group ?? ""
        if (!groups.includes(group)) groups.push(group)
    }
    if (groups.length < 2) return shown.map((option): ListRow => ({ kind: "option", option }))
    const rows: ListRow[] = []
    for (const group of groups) {
        const members = shown.filter((option) => (option.group ?? "") === group)
        const shut = foldable && !q && folded.has(group)
        if (group) rows.push({ kind: "head", group, count: members.length, foldable, folded: shut })
        if (!shut) for (const option of members) rows.push({ kind: "option", option })
    }
    return rows
}

const choosable = (row: ListRow | undefined): row is Extract<ListRow, { kind: "option" }> =>
    row?.kind === "option" && !row.option.disabled

/**
 * The state and keys of a Picker's or Menu's list. The arrow keys move between options and skip the headings; Enter
 * chooses the active option, or the first one when the pointer or the keys have not picked one yet.
 */
export function useOptionList({
    options,
    searchOptions = options,
    onPick,
    onOpenSub,
    onBack,
    startAt,
}: {
    options: ListOption[]
    /** What a search looks through, when it is more than the rows shown: a Menu searches its submenus too. */
    searchOptions?: ListOption[]
    onPick: (option: ListOption) => void
    onOpenSub?: (option: ListOption) => void
    onBack?: () => void
    /** The value of the option that is active when the list opens. */
    startAt?: string
}) {
    const [query, setQuery] = React.useState("")
    const [folded, setFolded] = React.useState<ReadonlySet<string>>(new Set())
    const [activeValue, setActiveValue] = React.useState(startAt)
    const rows = React.useMemo(
        () => listRows(query.trim() ? searchOptions : options, query, folded),
        [options, searchOptions, query, folded],
    )
    const found = rows.findIndex((row) => choosable(row) && row.option.value === activeValue)
    const active = found >= 0 ? found : rows.findIndex(choosable)

    const toggleFold = (group: string) =>
        setFolded((now) => {
            const next = new Set(now)
            if (next.has(group)) next.delete(group)
            else next.add(group)
            return next
        })

    const move = (from: number, step: 1 | -1) => {
        for (let n = 1; n <= rows.length; n++) {
            const row = rows[(from + step * n + rows.length * n) % rows.length]
            if (choosable(row)) return setActiveValue(row.option.value)
        }
    }

    const onKeyDown = (event: React.KeyboardEvent) => {
        if (event.nativeEvent.isComposing) return
        const row = rows[active]
        const option = choosable(row) ? row.option : undefined
        const keys: Record<string, (() => void) | undefined> = {
            ArrowDown: () => move(active, 1),
            ArrowUp: () => move(active < 0 ? 0 : active, -1),
            Home: () => move(-1, 1),
            End: () => move(0, -1),
            Enter: option && (() => onPick(option)),
            ArrowRight: option?.hasSub && onOpenSub ? () => onOpenSub(option) : undefined,
            ArrowLeft: onBack && !query ? onBack : undefined,
        }
        const run = keys[event.key]
        if (!run) return
        event.preventDefault()
        run()
    }

    return {
        query,
        setQuery: (text: string) => {
            setQuery(text)
            setActiveValue(undefined)
        },
        rows,
        active,
        setActiveValue,
        toggleFold,
        onKeyDown,
    }
}

export type OptionListState = ReturnType<typeof useOptionList>
