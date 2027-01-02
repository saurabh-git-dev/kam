import { Sparkles, StickyNote } from "@kam/ui/icons"
import type { Draft } from "../../hooks/useReminderForm"
import { templates } from "../../templates"

/** No reminders yet: what they are, and a start from a template or a blank note. */
export function RemindersEmpty({ start }: { start: (draft?: Partial<Draft>) => void }) {
    return (
        <div className="mt-6 grid gap-4">
            <div>
                <p className="font-medium">No reminders yet</p>
                <p className="text-sm text-ink-faint">
                    A note comes to your inbox when you set it. A Pilot reminder asks Pilot your
                    question at that time, as you, and sends you its answer.
                </p>
            </div>
            <ul className="grid gap-2 sm:grid-cols-2" aria-label="Templates">
                {templates.map((one) => (
                    <li key={one.name}>
                        <button
                            type="button"
                            onClick={() => start(one.draft)}
                            className="flex size-full items-start gap-3 rounded-lg border border-line bg-panel p-3 text-left hover:bg-hover"
                        >
                            <Sparkles size={16} className="mt-0.5 shrink-0 text-primary-text" />
                            <span>
                                <span className="block text-sm font-medium">{one.name}</span>
                                <span className="block text-xs text-ink-faint">{one.about}</span>
                            </span>
                        </button>
                    </li>
                ))}
                <li>
                    <button
                        type="button"
                        onClick={() => start()}
                        className="flex size-full items-start gap-3 rounded-lg border border-dashed border-line p-3 text-left hover:bg-hover"
                    >
                        <StickyNote size={16} className="mt-0.5 shrink-0 text-primary-text" />
                        <span>
                            <span className="block text-sm font-medium">A note</span>
                            <span className="block text-xs text-ink-faint">
                                Your own text, on the days and at the time you choose.
                            </span>
                        </span>
                    </button>
                </li>
            </ul>
        </div>
    )
}
