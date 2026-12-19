import {
    cn,
    Popover,
    PopoverContent,
    PopoverTrigger,
    Tooltip,
    TooltipContent,
    TooltipTrigger,
} from "@kam/ui"
import { Check, ChevronDown, Search } from "@kam/ui/icons"
import { WorkflowIcon } from "@kam/ui/workflow"
import { useState, type KeyboardEvent, type ReactNode } from "react"
import { Faces, Name } from "../../../../shared/components/People"
import {
    caption,
    field,
    fieldMenu,
    menu,
    multiLook,
    option,
    pickLook,
    search as searchBox,
} from "./styles"

export type Option = { id: string; text: string; display?: ReactNode; selected: boolean }

// The role of someone who only reads in the project, such as "Viewer"; empty when they may change items.
type Assignee = { id: string; name: string; email: string; readOnly?: string }

/** One person in an assignee picker. Someone who only reads stays, with their role and "read only" next to the name. */
export function personOption(person: Assignee, selected: boolean): Option {
    return {
        id: person.id,
        text: person.name + " " + person.email,
        selected,
        display: (
            <>
                <Faces people={[person]} />
                <Name {...person} />
                {person.readOnly && (
                    <span className="shrink-0 text-xs text-muted">
                        {person.readOnly} · read only
                    </span>
                )}
            </>
        ),
    }
}

/** One label in a picker: its own icon in its colour and its name, as the statuses show. */
export function labelOption(
    label: { id: string; name: string; icon?: string; color?: string },
    selected: boolean,
): Option {
    return {
        id: label.id,
        text: label.name,
        selected,
        display: (
            <>
                <WorkflowIcon icon={label.icon} color={label.color} />
                {label.name}
            </>
        ),
    }
}

/** Enter picks the first option, the down arrow goes to it. */
function searchKeys(event: KeyboardEvent<HTMLInputElement>) {
    if (event.nativeEvent.isComposing) return
    if (event.key !== "Enter" && event.key !== "ArrowDown") return
    event.preventDefault()
    const first = event.currentTarget
        .closest("[data-menu]")
        ?.querySelector<HTMLButtonElement>("[data-option]")
    if (event.key === "Enter") first?.click()
    else first?.focus()
}

/** The arrows go from option to option, and up from the first one back to the search. */
function optionKeys(event: KeyboardEvent<HTMLButtonElement>) {
    if (event.key !== "ArrowUp" && event.key !== "ArrowDown") return
    event.preventDefault()
    const current = event.currentTarget
    const next =
        event.key === "ArrowDown"
            ? current.nextElementSibling
            : (current.previousElementSibling ??
              current.closest("[data-menu]")?.querySelector("input"))
    if (next instanceof HTMLElement) next.focus()
}

/** A button that opens a menu of options to choose one or several of, with a search when there are many. */
export function ItemPicker({
    title,
    name,
    fieldId,
    container,
    hint,
    shortcut,
    options,
    children,
    onChoose,
    busy,
    disabled,
    multiple = false,
    search,
    onSearch,
    look,
    chevron = true,
    narrow = false,
}: {
    title: string
    name: string
    fieldId?: string
    container?: HTMLElement | null
    hint?: string[]
    shortcut?: string
    options: Option[]
    children: ReactNode
    onChoose: (id: string) => void
    busy: boolean
    disabled: boolean
    multiple?: boolean
    search?: string
    /** Told what is typed, for options that the server searches. */
    onSearch?: (text: string) => void
    /** The trigger's own classes, in place of the open item's look. */
    look?: string
    /** Without the arrow after one value, as on a card. */
    chevron?: boolean
    /** A smaller menu, for a few short options such as the priorities. */
    narrow?: boolean
}) {
    const [open, setOpen] = useState(false)
    const [query, setText] = useState("")
    const setQuery = (text: string) => {
        setText(text)
        onSearch?.(text)
    }
    const filtered = options.filter((o) =>
        o.text.toLowerCase().includes(query.trim().toLowerCase()),
    )
    // data-look is what the open item styles its pickers by.
    const own = !look && !fieldId
    const triggerLook = fieldId ? field : (look ?? (multiple ? multiLook : pickLook))
    const trigger = (
        <PopoverTrigger
            type="button"
            id={fieldId}
            name={name}
            aria-label={title}
            aria-keyshortcuts={shortcut}
            disabled={disabled}
            className={triggerLook}
            data-look={own ? (multiple ? "multi" : "pick") : undefined}
        >
            {children}
            {chevron && !multiple && !disabled && <ChevronDown size={12} />}
        </PopoverTrigger>
    )
    return (
        <Popover
            open={open}
            onOpenChange={(v) => {
                setOpen(v)
                setQuery("")
            }}
        >
            {fieldId && <label htmlFor={fieldId}>{title}</label>}
            {hint?.length ? (
                <Tooltip delay={180} disabled={open}>
                    <TooltipTrigger render={<span className="inline-flex" />}>
                        {trigger}
                    </TooltipTrigger>
                    <TooltipContent
                        className="z-75 w-max max-w-[min(90vw,var(--available-width,90vw))] shadow-[0_3px_12px_#0002]"
                        sideOffset={8}
                    >
                        <span className="grid max-h-[min(45dvh,calc(var(--available-height,50dvh)-14px))] max-w-full gap-0.75 overflow-auto whitespace-nowrap">
                            {hint.map((person, i) => (
                                <span key={i}>{person}</span>
                            ))}
                        </span>
                    </TooltipContent>
                </Tooltip>
            ) : (
                trigger
            )}
            <PopoverContent
                container={container}
                aria-label={title}
                align="start"
                data-menu
                className={cn(
                    fieldId ? fieldMenu : menu,
                    narrow && "w-[min(180px,calc(100vw-24px))]",
                )}
            >
                {search ? (
                    <label className={searchBox}>
                        <Search size={14} />
                        <input
                            autoFocus
                            onKeyDown={searchKeys}
                            type="search"
                            aria-label={search}
                            placeholder={search}
                            value={query}
                            onChange={(e) => setQuery(e.target.value)}
                        />
                    </label>
                ) : (
                    <div className={caption}>{title}</div>
                )}
                <div className="min-h-0 overflow-auto">
                    {filtered.map((o) => (
                        <button
                            key={o.id}
                            type="button"
                            data-option
                            onKeyDown={optionKeys}
                            className={option}
                            aria-label={o.text}
                            aria-pressed={o.selected}
                            aria-disabled={busy}
                            onClick={() => {
                                if (busy) return
                                if (multiple || !o.selected) onChoose(o.id)
                                if (!multiple) setOpen(false)
                            }}
                        >
                            {o.display ?? o.text}
                            {o.selected && <Check className="ml-auto text-accent" size={14} />}
                        </button>
                    ))}
                    {!filtered.length && <p className={caption}>No matches</p>}
                </div>
            </PopoverContent>
        </Popover>
    )
}
