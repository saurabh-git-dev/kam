import { Input, Label, Textarea } from "@kam/ui"
import { Sparkles, StickyNote } from "@kam/ui/icons"
import { Pill } from "../../../account/components/Notifications/Choices"
import { blank, type ReminderForm } from "../../hooks/useReminderForm"
import { templates } from "../../templates"

/** Step 1: a note to send as it is, or a prompt that Pilot answers at each run. */
export function What({ form, editing }: { form: ReminderForm; editing: boolean }) {
    const { draft, change } = form
    const pilot = draft.kind === "pilot"
    return (
        <div className="grid gap-4">
            {!editing && (
                <>
                    <div role="group" aria-labelledby="reminder-templates" className="grid gap-1.5">
                        <span id="reminder-templates" className="text-sm font-medium">
                            Start from a template
                        </span>
                        <div className="flex flex-wrap gap-1.5">
                            <Pill
                                on={templates.every((one) => one.draft.title !== draft.title)}
                                disabled={false}
                                onClick={() => change(blank())}
                            >
                                No template
                            </Pill>
                            {templates.map((one) => (
                                <Pill
                                    key={one.name}
                                    on={draft.title === one.draft.title}
                                    disabled={false}
                                    onClick={() => change(blank(one.draft))}
                                >
                                    {one.name}
                                </Pill>
                            ))}
                        </div>
                    </div>
                    <div role="group" aria-label="Kind" className="flex flex-wrap gap-1.5">
                        <Pill on={!pilot} disabled={false} onClick={() => change({ kind: "note" })}>
                            <StickyNote size={13} className="mr-1 inline" />
                            Note
                        </Pill>
                        <Pill on={pilot} disabled={false} onClick={() => change({ kind: "pilot" })}>
                            <Sparkles size={13} className="mr-1 inline" />
                            Pilot
                        </Pill>
                    </div>
                </>
            )}
            <p className="text-xs text-ink-faint">
                {pilot
                    ? "Pilot answers your prompt at each run, with what you can see then, and sends its answer. Each run costs a little."
                    : "The text is sent as it is, at each run."}
            </p>
            <div className="grid gap-1.5">
                <Label htmlFor="reminder-title">Title</Label>
                <Input
                    id="reminder-title"
                    required
                    maxLength={120}
                    value={draft.title}
                    onChange={(e) => change({ title: e.target.value })}
                />
            </div>
            <div className="grid gap-1.5">
                <Label htmlFor="reminder-body">{pilot ? "What Pilot should do" : "Text"}</Label>
                <Textarea
                    id="reminder-body"
                    required
                    rows={5}
                    maxLength={8000}
                    placeholder={pilot ? "List my overdue work items" : "Markdown works here"}
                    value={draft.body}
                    onChange={(e) => change({ body: e.target.value })}
                />
            </div>
        </div>
    )
}
