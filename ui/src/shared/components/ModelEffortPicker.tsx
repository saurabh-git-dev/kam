import type { Available } from "@kam/api"
import { useState } from "react"
import { cn, Popover, PopoverContent, PopoverTrigger } from "@kam/ui"
import { Check, ChevronDown, Search } from "@kam/ui/icons"
import { effortName, EffortIcon, ProviderMark } from "./ModelSelect"

const looks = {
    /** Plain, for a row of tools such as the chat's composer. */
    bare: "inline-flex h-7 max-w-64 min-w-0 items-center gap-1.5 rounded-md px-1.5 text-[13px] text-muted hover:bg-muted hover:text-foreground aria-expanded:bg-muted disabled:opacity-50",
    field: "inline-flex h-8 max-w-80 min-w-0 items-center gap-1.5 rounded-[7px] border border-line bg-background px-2.5 text-sm hover:border-(--link) aria-expanded:border-(--link) disabled:opacity-50",
}
const option = cn(
    "flex w-full items-center gap-2 rounded-[5px] px-2 py-1.5 text-left text-[13px] hover:bg-accent focus-visible:bg-accent",
)
const caption = cn("flex items-center justify-between gap-3 px-2 py-1.5 text-xs text-muted")

const name = (one: Available) => one.name || one.model

export type ModelEffort = { model: string; effort: string }

/**
 * A model and how hard it thinks, in one button. Its menu has the models on the left, with a search, and the levels
 * of the model shown on the right. A model without levels has no right side.
 */
export function ModelEffortPicker({
    label,
    models,
    value,
    disabled,
    look = "field",
    placeholder = "Choose a model",
    onChange,
}: {
    label: string
    models: Available[]
    value: ModelEffort | null
    disabled?: boolean
    look?: keyof typeof looks
    placeholder?: string
    onChange: (next: ModelEffort) => void
}) {
    const [open, setOpen] = useState(false)
    const [query, setQuery] = useState("")
    const chosen = models.find((one) => one.id === value?.model)
    // The model whose levels are shown: the one pointed at, else the chosen one.
    const [pointed, setPointed] = useState<string>()
    const shown = models.find((one) => one.id === pointed) ?? chosen
    const levels = shown?.effortLevels ?? []
    const find = query.trim().toLowerCase()
    const listed = models.filter((one) => (one.name + " " + one.model).toLowerCase().includes(find))
    const pick = (next: ModelEffort) => {
        onChange(next)
        setOpen(false)
    }
    // A model keeps the level it had when it has that one too.
    const keep = (to: Available) =>
        value?.effort && to.effortLevels?.includes(value.effort as never) ? value.effort : ""
    return (
        <Popover
            open={open}
            onOpenChange={(next) => {
                setOpen(next)
                setQuery("")
                setPointed(undefined)
            }}
        >
            <PopoverTrigger
                type="button"
                aria-label={label}
                disabled={disabled}
                className={looks[look]}
            >
                {chosen && <ProviderMark provider={chosen.provider} />}
                <span className={cn("truncate", !chosen && "text-muted")}>
                    {chosen ? name(chosen) : placeholder}
                </span>
                {chosen && !!chosen.effortLevels?.length && (
                    <span className="shrink-0 font-medium text-foreground">
                        {value?.effort ? effortName(value.effort) : "Default"}
                    </span>
                )}
                <ChevronDown size={12} className="shrink-0" />
            </PopoverTrigger>
            <PopoverContent
                aria-label={label}
                align="end"
                className={cn(
                    "z-60 flex max-h-[min(380px,65dvh,var(--available-height,65dvh))] w-auto max-w-[calc(100vw-24px)] flex-row gap-0 overflow-hidden p-0 shadow-[0_8px_26px_#0002,0_0_0_1px_var(--border)]",
                )}
            >
                <div className="flex min-h-0 w-60 min-w-0 flex-col p-1.25">
                    <label className="flex items-center gap-1.5 border-b border-line px-1.75 pb-1.25 text-muted focus-within:border-primary">
                        <Search size={14} />
                        <input
                            autoFocus
                            type="search"
                            aria-label="Search models"
                            placeholder="Search models"
                            value={query}
                            className="m-0 min-w-0 flex-1 border-none bg-transparent px-0 py-1.25 outline-none"
                            onChange={(event) => setQuery(event.target.value)}
                        />
                    </label>
                    <div className="min-h-0 overflow-auto pt-0.75">
                        {listed.map((one) => (
                            <button
                                key={one.id}
                                type="button"
                                className={cn(option, one.id === shown?.id && "bg-accent/60")}
                                aria-pressed={one.id === chosen?.id}
                                onMouseEnter={() => setPointed(one.id)}
                                onFocus={() => setPointed(one.id)}
                                onClick={() => pick({ model: one.id, effort: keep(one) })}
                            >
                                <ProviderMark provider={one.provider} />
                                <span className="truncate">{name(one)}</span>
                                {one.id === chosen?.id && (
                                    <Check className="ml-auto shrink-0 text-accent" size={14} />
                                )}
                            </button>
                        ))}
                        {!listed.length && <p className={caption}>No matches</p>}
                    </div>
                </div>
                {shown && levels.length > 0 && (
                    <div
                        role="group"
                        aria-label={"Effort of " + name(shown)}
                        className="flex min-h-0 w-44 flex-col overflow-auto border-l border-line p-1.25"
                    >
                        <p className={caption}>
                            Effort <span className="truncate">{name(shown)}</span>
                        </p>
                        {["", ...levels].map((level) => {
                            const on = shown.id === chosen?.id && level === (value?.effort ?? "")
                            return (
                                <button
                                    key={level}
                                    type="button"
                                    className={option}
                                    aria-pressed={on}
                                    onClick={() => pick({ model: shown.id, effort: level })}
                                >
                                    <EffortIcon level={level} />
                                    {effortName(level)}
                                    {on && <Check className="ml-auto text-accent" size={14} />}
                                </button>
                            )
                        })}
                    </div>
                )}
            </PopoverContent>
        </Popover>
    )
}
