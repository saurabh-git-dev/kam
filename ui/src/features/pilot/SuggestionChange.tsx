import type { Field, ShownSuggestion } from "@kam/api"
import type { ReactNode } from "react"
import { ChevronRight } from "@kam/ui/icons"
import { Collapsible, CollapsibleContent, CollapsibleTrigger, cn } from "@kam/ui"
import { suggestedFileURL } from "../../shared/api/hooks/pilotFiles"
import { ItemKeyLink } from "../../shared/editor/ItemReferences"
import { Markdown } from "../../shared/editor/Markdown"
import { dayText } from "../../shared/lib/dates"
import { PilotFile } from "./PilotFile"

export type Suggestion = ShownSuggestion

const names: Record<string, string> = { state: "Status", parent: "Part of", project: "Move" }
const label = (name: string) => names[name] ?? name[0].toUpperCase() + name.slice(1)

/** New work always takes its title and status, and a move to another project its target and status (ATL-268). */
export const required = (suggestion: Suggestion, field: Field) =>
    (suggestion.new && field.name === "title") ||
    ((suggestion.new || suggestion.fields.some((one) => one.name === "project")) &&
        (field.name === "project" || field.name === "state"))

function shown(field: Field, side: "old" | "new") {
    const value = side === "old" ? field.old : field.new
    if (field.name === "priority")
        return value === "none" ? "No priority" : value[0].toUpperCase() + value.slice(1)
    if (field.name.endsWith("date") && value) return dayText(value)
    return (side === "old" ? field.oldText : field.newText) || value || "None"
}

const added = cn("font-[550] no-underline")

/** One changed value, such as "Status: Todo → Done". New work has nothing from before to show. */
export function Change({ field, isNew, chat }: { field: Field; isNew: boolean; chat: string }) {
    if (field.name === "file")
        return (
            <>
                <span className="sr-only">Attach a copy of </span>
                <PilotFile
                    name={field.newText || "File"}
                    mediaType={field.file?.mediaType ?? ""}
                    size={field.file?.size ?? 0}
                    src={suggestedFileURL(chat, field)}
                />
            </>
        )
    if (field.name === "assignee" || field.name === "label")
        return (
            <>
                {label(field.name)}:{" "}
                {field.new ? (
                    <ins className={added}>
                        {!isNew && "add "}
                        {field.newText}
                    </ins>
                ) : (
                    <del className={added + " text-destructive"}>remove {field.oldText}</del>
                )}
            </>
        )
    return (
        <>
            {label(field.name)}:{" "}
            {!isNew && (
                <>
                    <span className="text-muted">{shown(field, "old")}</span>{" "}
                    <span aria-label="to">→</span>{" "}
                </>
            )}
            <ins className={added}>
                {field.name === "parent" ? (
                    <ItemKeyLink label={field.newText!} />
                ) : (
                    shown(field, "new")
                )}
            </ins>
        </>
    )
}

const body = cn("max-h-70 overflow-auto rounded-lg bg-canvas px-3 py-2")

/** A description or comment, with what was there before when Pilot rewrites it. `children` is its tick box. */
export function LongText({
    field,
    isNew,
    children,
}: {
    field: Field
    isNew: boolean
    children?: ReactNode
}) {
    const before = field.old.trim()
    const more = before && field.new.startsWith(before) ? field.new.slice(before.length).trim() : ""
    let heading = "New description"
    if (field.name === "comment") heading = "Comment"
    else if (isNew || !before) heading = "Description"
    else if (more) heading = "Added to the description"
    return (
        <div className="grid gap-1">
            {children ? (
                <Tick>
                    {children}
                    {heading}
                </Tick>
            ) : (
                <strong className="font-medium text-muted">{heading}</strong>
            )}
            {/* Focusable, so that a long text scrolls from the keyboard too. */}
            <div className={body} tabIndex={0} role="group" aria-label={heading}>
                <Markdown text={more || field.new || "*Empty*"} pilot />
            </div>
            {!isNew && before && !more && field.name === "description" && (
                <Collapsible>
                    <CollapsibleTrigger className="group/old flex items-center gap-1 font-medium text-muted">
                        <ChevronRight
                            size={13}
                            className="transition-transform group-aria-expanded/old:rotate-90"
                            aria-hidden
                        />
                        Current description
                    </CollapsibleTrigger>
                    <CollapsibleContent className={body + " mt-1"}>
                        <Markdown text={field.old} pilot />
                    </CollapsibleContent>
                </Collapsible>
            )}
        </div>
    )
}

/** A value with the box that takes it or leaves it out. Without a box it is simply shown. */
export function Tick({ children }: { children: ReactNode }) {
    return (
        <label className="flex w-fit items-baseline gap-2 has-[input]:cursor-pointer has-[input:not(:checked)]:text-muted-foreground [&_input]:size-3.5 [&_input]:flex-none [&_input]:translate-y-0.5">
            {children}
        </label>
    )
}
