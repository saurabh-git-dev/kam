import { useId, useState, type FormEvent } from "react"
import { useMutation, useQuery } from "@tanstack/react-query"
import { Button, Dialog, DialogContent, DialogTitle, Field, FieldLabel, Input } from "@kam/ui"
import { editSuggestionOptions, pilotKeys } from "../../shared/api/hooks/pilot"
import { projectPeopleOptions } from "../../shared/api/hooks/projects"
import { useAction } from "../../shared/api/useAction"
import { ErrorText } from "../../shared/components/ErrorText"
import type { Mentionable } from "../../shared/editor/Mentions"
import { needsMarkdown, TextEditor } from "../../shared/editor/TextEditor"
import { saveWithFiles } from "../../shared/editor/unavailableFiles"
import { uploadDraft } from "../../shared/editor/uploadFile"
import { confirm } from "../../shared/lib/confirm"
import type { Suggestion } from "./SuggestionChange"

type Texts = { title?: string; description?: string; comment?: string }

export function SuggestionEdit({
    suggestion,
    workspace,
    chat,
    close,
}: {
    suggestion: Suggestion
    workspace: string
    chat: string
    close: () => void
}) {
    // The list can be read again while someone writes. Their text stays, and so does what it is compared with.
    const [before] = useState<Texts>(() => {
        const text = (name: string) => suggestion.fields.find((field) => field.name === name)?.new
        return { title: text("title"), description: text("description"), comment: text("comment") }
    })
    const [texts, setTexts] = useState(before)
    const [uploading, setUploading] = useState({ description: false, comment: false })
    const people = useQuery(projectPeopleOptions(workspace, suggestion.project))
    const edit = useAction(editSuggestionOptions(), [pilotKeys.suggestions(workspace, chat)], close)
    const check = useMutation({
        mutationFn: ({ description = "", comment = "" }: Texts) =>
            saveWithFiles(description + "\n\n" + comment, {}),
        onSuccess: (goOn, body) => {
            if (goOn) edit.mutate({ chat, suggestion: suggestion.id, body })
        },
    })
    const saving = check.isPending || edit.isPending
    const changed =
        uploading.description ||
        uploading.comment ||
        (["title", "description", "comment"] as const).some((name) => texts[name] !== before[name])
    const id = useId()

    function leave() {
        if (saving) return
        if (!changed) return close()
        confirm(
            {
                title: "Close without saving?",
                about: "Your changes to this suggestion will be lost.",
                action: "Discard changes",
                cancel: "Keep editing",
                danger: true,
            },
            close,
        )
    }
    function submit(event: FormEvent) {
        event.preventDefault()
        if (saving) return
        edit.reset()
        check.mutate(texts)
    }
    const write = (name: "description" | "comment") => (text: string, busy: boolean) => {
        setTexts((was) => ({ ...was, [name]: text }))
        setUploading((was) => ({ ...was, [name]: busy }))
    }
    return (
        <Dialog open onOpenChange={(next) => !next && leave()}>
            {/* Its top stays in place, so the grip under the comment follows the pointer. */}
            <DialogContent
                className="top-[7dvh] z-100 flex max-h-[86dvh] translate-y-0 flex-col gap-0 p-0 sm:max-w-3xl"
                overlayClassName="z-90"
            >
                <header className="border-b py-4 pr-12 pl-5">
                    <DialogTitle className="truncate text-sm font-semibold">
                        Edit suggestion{suggestion.item && " for " + suggestion.item}
                    </DialogTitle>
                </header>
                {/* oxlint-disable-next-line jsx-a11y/no-noninteractive-element-interactions -- Ctrl+Enter in any field saves, and Escape in the editor closes */}
                <form
                    className="flex min-h-0 flex-col"
                    onSubmit={submit}
                    onKeyDownCapture={(event) => {
                        // Before the editor, which would put a line break in place of the selected text. Not in the
                        // windows for drawings and pictures, which open from the editor.
                        if (event.key !== "Enter" || !(event.ctrlKey || event.metaKey)) return
                        if ((event.target as Element).closest("dialog")) return
                        event.preventDefault()
                        event.stopPropagation()
                        event.currentTarget.requestSubmit()
                    }}
                    onKeyDown={(event) => {
                        // The editor keeps Escape for itself, so the dialog would not hear of it.
                        if (event.key === "Escape" && document.activeElement?.matches(".tiptap"))
                            leave()
                    }}
                >
                    <div
                        inert={saving}
                        className="grid min-h-0 grid-cols-[minmax(0,1fr)] content-start gap-5 overflow-x-hidden overflow-y-auto p-5 inert:opacity-60"
                    >
                        {before.title !== undefined && (
                            <Field>
                                <FieldLabel htmlFor={id}>Title</FieldLabel>
                                <Input
                                    id={id}
                                    value={texts.title}
                                    maxLength={250}
                                    required
                                    onChange={(event) =>
                                        setTexts({ ...texts, title: event.target.value })
                                    }
                                />
                            </Field>
                        )}
                        {before.description !== undefined && (
                            <LongField
                                inline={!needsMarkdown(before.description)}
                                label="Description"
                                text={before.description}
                                people={people.data}
                                rows={12}
                                autoFocus={before.title === undefined}
                                change={write("description")}
                            />
                        )}
                        {before.comment !== undefined && (
                            <LongField
                                label="Comment"
                                text={before.comment}
                                people={people.data}
                                required
                                rows={2}
                                autoFocus={
                                    before.title === undefined && before.description === undefined
                                }
                                change={write("comment")}
                            />
                        )}
                        <ErrorText error={people.error} />
                    </div>
                    <footer className="flex flex-wrap items-center justify-end gap-2 border-t px-5 py-3">
                        <ErrorText error={check.error ?? edit.error} />
                        <Button type="button" variant="outline" disabled={saving} onClick={leave}>
                            Cancel
                        </Button>
                        <Button type="submit" disabled={!changed || saving}>
                            {saving ? "Saving…" : "Save"}
                        </Button>
                    </footer>
                </form>
            </DialogContent>
        </Dialog>
    )
}

function LongField({
    inline = false,
    label,
    text,
    people = [],
    required,
    rows,
    autoFocus,
    change,
}: {
    /** Written where it stands, as an item's description. Otherwise in a box, as a comment in the item panel. */
    inline?: boolean
    label: string
    text: string
    people?: Mentionable[]
    required?: boolean
    rows: number
    autoFocus: boolean
    change: (text: string, busy: boolean) => void
}) {
    return (
        <div className="grid grid-cols-[minmax(0,1fr)] gap-2">
            <span className="font-medium" aria-hidden>
                {label}
            </span>
            <div
                className={
                    inline
                        ? "rounded-lg border border-input py-2 pr-3 pl-7 wrap-anywhere"
                        : "[&_.format-bar]:gap-px [&_.format-bar_button]:p-1"
                }
            >
                <TextEditor
                    inline={inline}
                    label={label}
                    name={label.toLowerCase()}
                    defaultValue={text}
                    required={required}
                    rows={rows}
                    autoFocus={autoFocus}
                    people={people}
                    upload={uploadDraft}
                    onChange={change}
                />
            </div>
        </div>
    )
}
