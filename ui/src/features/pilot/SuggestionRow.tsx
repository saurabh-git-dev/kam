import type { Field } from "@kam/api"
import { useState } from "react"
import { Button } from "@kam/ui"
import { Check } from "@kam/ui/icons"
import { ItemKeyLink } from "../../shared/editor/ItemReferences"
import type { Action } from "./hooks/useSuggestions"
import { Change, LongText, required, Tick, type Suggestion } from "./SuggestionChange"
import { SuggestionEdit } from "./SuggestionEdit"

const longFields = ["title", "description", "comment"]
const long = (field: Field) => field.name === "description" || field.name === "comment"

const outcomes: Record<Suggestion["status"], string> = {
    open: "",
    applied: "Applied",
    dismissed: "Dismissed",
    undone: "Undone",
    expired: "Expired. Ask Pilot for a new one.",
}

function outcome({ new: isNew, status }: Suggestion) {
    if (isNew && status === "applied") return "Created"
    if (isNew && status === "undone") return "Undone. The work item is archived."
    return outcomes[status]
}

/** One suggested change or new work item, with the values it takes and its buttons. */
export function SuggestionRow({
    suggestion,
    chat,
    problem,
    busy,
    ticked,
    tick,
    decide,
    refresh,
}: {
    suggestion: Suggestion
    chat: string
    problem?: string
    busy: boolean
    ticked: number[]
    tick: (index: number) => void
    decide: (action: Action, ids: string[]) => void
    refresh: () => void
}) {
    const [editing, setEditing] = useState(false)
    const { fields, status } = suggestion
    const open = status === "open"
    const gone = status === "dismissed" || status === "expired"
    const title = fields.find((field) => field.name === "title")
    const box = (field: Field) => {
        const index = fields.indexOf(field)
        return open && fields.length > 1 && !required(suggestion, field) ? (
            <input
                type="checkbox"
                checked={ticked.includes(index)}
                disabled={busy}
                onChange={() => tick(index)}
            />
        ) : undefined
    }
    const heading = suggestion.new ? title!.new : suggestion.title
    const name = suggestion.item || heading
    return (
        <li
            className="grid grid-cols-[minmax(0,1fr)] gap-2 border-t border-line py-3"
            data-status={status}
            aria-label={name}
        >
            <div className="flex flex-wrap items-center gap-x-2.5 gap-y-1.5">
                {suggestion.item && <ItemKeyLink label={suggestion.item} />}
                <strong
                    className={
                        "min-w-0 wrap-anywhere" +
                        (gone || status === "undone" ? " text-muted line-through" : "")
                    }
                >
                    {heading}
                </strong>
                {!open && (
                    <span className="ml-auto inline-flex items-center gap-1 text-muted">
                        {status === "applied" && <Check size={13} aria-hidden />}
                        {outcome(suggestion)}
                    </span>
                )}
                {/* Away from where Apply was, so a double click there does not undo it. */}
                {status === "applied" && (
                    <Button
                        size="sm"
                        variant="outline"
                        disabled={busy}
                        aria-label={"Undo: " + name}
                        onClick={() => decide("undo", [suggestion.id])}
                    >
                        Undo
                    </Button>
                )}
            </div>
            {editing && open && (
                <SuggestionEdit
                    suggestion={suggestion}
                    chat={chat}
                    done={(saved) => {
                        setEditing(false)
                        if (saved) refresh()
                    }}
                />
            )}
            {!(editing && open) && !gone && (
                <>
                    <ul className="grid gap-1 empty:hidden">
                        {fields
                            .filter((field) => !long(field) && !(suggestion.new && field === title))
                            .map((field, i) => (
                                <li key={i}>
                                    <Tick>
                                        {box(field)}
                                        <span>
                                            <Change
                                                field={field}
                                                isNew={suggestion.new}
                                                chat={chat}
                                            />
                                        </span>
                                    </Tick>
                                </li>
                            ))}
                    </ul>
                    {fields.filter(long).map((field) => (
                        <LongText key={field.name} field={field} isNew={suggestion.new}>
                            {box(field)}
                        </LongText>
                    ))}
                </>
            )}
            {problem && <p role="alert">{problem}</p>}
            {!editing && open && (
                <div className="flex flex-wrap gap-2">
                    <Button
                        size="sm"
                        disabled={busy || !ticked.length}
                        aria-label={"Apply: " + name}
                        onClick={() => decide("apply", [suggestion.id])}
                    >
                        {suggestion.new ? "Create" : "Apply"}
                    </Button>
                    {fields.some((field) => longFields.includes(field.name)) && (
                        <Button
                            size="sm"
                            variant="outline"
                            disabled={busy}
                            aria-label={"Edit: " + name}
                            onClick={() => setEditing(true)}
                        >
                            Edit
                        </Button>
                    )}
                    <Button
                        size="sm"
                        variant="ghost"
                        disabled={busy}
                        aria-label={"Dismiss: " + name}
                        onClick={() => decide("dismiss", [suggestion.id])}
                    >
                        Dismiss
                    </Button>
                </div>
            )}
        </li>
    )
}
