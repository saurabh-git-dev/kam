import { useId, useState } from "react"
import { useMutation } from "@tanstack/react-query"
import { Button, Field, FieldLabel, Input, Textarea } from "@kam/ui"
import { editSuggestionOptions } from "../../shared/api/hooks/pilot"
import { ErrorText } from "../../shared/components/ErrorText"
import type { Suggestion } from "./SuggestionChange"

// How mentions are stored: [@Name](person:ID) and [#KEY-1](item:ID).
const stored = /\[([@#][^\]\n]+)\]\((?:person|item):[0-9a-f-]{36}\)/g

/** Changes the title, description or comment of a suggestion before it is applied. */
export function SuggestionEdit({
    suggestion,
    chat,
    done,
}: {
    suggestion: Suggestion
    chat: string
    done: (saved: boolean) => void
}) {
    const text = (name: string) =>
        suggestion.fields.find((field) => field.name === name)?.new.replace(stored, "$1")
    /** Puts back the people and work items that were mentioned. kam looks up names that were added. */
    const written = (name: string, value?: string) => {
        for (const [whole, shownAs] of (
            suggestion.fields.find((field) => field.name === name)?.new ?? ""
        ).matchAll(stored))
            value = value?.replace(shownAs, () => whole.replace("](", "]\0("))
        return value?.replaceAll("\0", "")
    }
    const [title, setTitle] = useState(text("title"))
    const [description, setDescription] = useState(text("description"))
    const [comment, setComment] = useState(text("comment"))
    const save = useMutation({ ...editSuggestionOptions(), onSuccess: () => done(true) })
    const id = useId()
    return (
        <form
            className="grid gap-2.5"
            onSubmit={(event) => {
                event.preventDefault()
                save.mutate({
                    chat,
                    suggestion: suggestion.id,
                    body: {
                        title,
                        description: written("description", description),
                        comment: written("comment", comment),
                    },
                })
            }}
        >
            {title !== undefined && (
                <Field>
                    <FieldLabel htmlFor={id + "title"}>Title</FieldLabel>
                    <Input
                        id={id + "title"}
                        value={title}
                        maxLength={250}
                        required
                        onChange={(event) => setTitle(event.target.value)}
                    />
                </Field>
            )}
            {description !== undefined && (
                <Field>
                    <FieldLabel htmlFor={id + "description"}>Description</FieldLabel>
                    <Textarea
                        id={id + "description"}
                        rows={6}
                        maxLength={10000}
                        value={description}
                        onChange={(event) => setDescription(event.target.value)}
                    />
                </Field>
            )}
            {comment !== undefined && (
                <Field>
                    <FieldLabel htmlFor={id + "comment"}>Comment</FieldLabel>
                    <Textarea
                        id={id + "comment"}
                        rows={4}
                        maxLength={10000}
                        required
                        value={comment}
                        onChange={(event) => setComment(event.target.value)}
                    />
                </Field>
            )}
            <ErrorText error={save.error} />
            <div className="flex gap-2">
                <Button size="sm" type="submit" disabled={save.isPending}>
                    Save
                </Button>
                <Button size="sm" type="button" variant="ghost" onClick={() => done(false)}>
                    Cancel
                </Button>
            </div>
        </form>
    )
}
