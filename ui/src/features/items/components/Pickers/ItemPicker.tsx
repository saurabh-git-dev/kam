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
import { Fragment, useState, type KeyboardEvent, type ReactNode } from "react"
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

/** group: the heading an option is listed under; options of one group follow each other. */
export type Option = {
    id: string
    text: string
    display?: ReactNode
    selected: boolean
    group?: string
}

// The role of someone who only reads in the project, such as "Viewer"; empty when they may change items.
type Assignee = { id: string; name: string; readOnly?: string }

export function personOption(person: Assignee, selected: boolean): Option {
    return {
        id: person.id,
        text: person.name,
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
    onSearch?: (text: string) => void
    look?: string
    chevron?: boolean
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
                    {filtered.map((o, i) => (
                        <Fragment key={o.id}>
                            {o.group && o.group !== filtered[i - 1]?.group && (
                                <div className={caption}>{o.group}</div>
                            )}
                            <button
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
                        </Fragment>
                    ))}
                    {!filtered.length && <p className={caption}>No matches</p>}
                </div>
            </PopoverContent>
        </Popover>
    )
}
