import type { Field } from "@kam/api"
import { useState } from "react"
import { Button } from "@kam/ui"
import { Check } from "@kam/ui/icons"
import { ItemKeyLink } from "../../shared/editor/ItemReferences"
import type { Action } from "./hooks/useSuggestions"
import { Change, LongText, required, Tick, type Suggestion } from "./SuggestionChange"
import { SuggestionEdit } from "./SuggestionEdit"
import { Offer } from "./SuggestionOffer"

const longFields = ["title", "description", "comment"]
const long = (field: Field) => field.name === "description" || field.name === "comment"

const outcomes: Record<Suggestion["status"], string> = {
    open: "",
    waiting: "Waits for an earlier step.",
    applied: "Applied",
    dismissed: "Dismissed",
    cancelled: "Cancelled, because an earlier step did not happen.",
    failed: "Failed.",
    undone: "Undone",
    expired: "This card has expired. Ask Pilot again.",
}

function outcome({ new: isNew, status, failure, direct }: Suggestion) {
    if (direct && status === "applied") return isNew ? "Created by Pilot" : "Done by Pilot"
    if (isNew && status === "applied") return "Created"
    if (isNew && status === "undone") return "Undone. The work item is archived."
    if (status === "failed" && failure) return `Failed: ${failure}`
    return outcomes[status]
}

export function SuggestionRow({
    suggestion,
    workspace,
    chat,
    problem,
    offer,
    forget,
    busy,
    ticked,
    tick,
    decide,
}: {
    suggestion: Suggestion
    workspace: string
    chat: string
    problem?: string
    offer?: string
    forget: () => void
    busy: boolean
    ticked: number[]
    tick: (index: number) => void
    decide: (action: Action, ids: string[]) => void
}) {
    const [editing, setEditing] = useState(false)
    const { fields, status } = suggestion
    const open = status === "open"
    const gone =
        status === "dismissed" ||
        status === "expired" ||
        status === "cancelled" ||
        status === "failed"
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
                        (gone || status === "undone" ? " text-ink-faint line-through" : "")
                    }
                >
                    {heading}
                </strong>
                {!open && (
                    <span className="ml-auto inline-flex items-center gap-1 text-ink-faint">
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
            {/* Stays when the suggestion expires meanwhile, so the text is not lost. */}
            {editing && (
                <SuggestionEdit
                    suggestion={suggestion}
                    workspace={workspace}
                    chat={chat}
                    close={() => setEditing(false)}
                />
            )}
            {!gone && (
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
            {open && suggestion.reason && <p className="text-ink-faint">{suggestion.reason}</p>}
            {problem && <p role="alert">{problem}</p>}
            <Offer
                offer={offer}
                isNew={suggestion.new}
                busy={busy}
                act={(action) => decide(action, [suggestion.id])}
                forget={forget}
            />
            {open && (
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
