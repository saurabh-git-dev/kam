import { Button } from "@kam/ui"
import { Plus } from "@kam/ui/icons"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { LoadingRows } from "../../../../shared/components/Loading"
import { tabs, useReminders } from "../../hooks/useReminders"
import { ReminderDialog } from "../ReminderDialog"
import { ReminderRow } from "../ReminderRow"
import { RemindersEmpty } from "./RemindersEmpty"

/** Your own notes and Pilot prompts on a schedule: what is set now first, then making one. */
export function Reminders({ workspace }: { workspace: string }) {
    const page = useReminders(workspace)
    const { list, tab } = page
    return (
        <div>
            <div className="flex flex-wrap items-center gap-3 text-xs">
                <div className="flex items-center rounded-lg border border-line bg-soft p-1">
                    {tabs.map((label) => (
                        <button
                            type="button"
                            key={label}
                            aria-pressed={tab === label}
                            onClick={() => page.setTab(label)}
                            className="rounded-md px-2 py-1.5 font-medium text-muted hover:text-foreground aria-pressed:bg-panel aria-pressed:text-foreground aria-pressed:shadow-sm"
                        >
                            {label}
                        </button>
                    ))}
                </div>
                <Button size="sm" className="ml-auto" onClick={() => page.create()}>
                    <Plus size={15} />
                    New reminder
                </Button>
            </div>
            <ErrorText error={page.error} className="mt-3" />
            {list.isPending && <LoadingRows label="Loading reminders" rows={4} />}
            <ErrorText error={list.error} className="mt-3" />
            {list.isSuccess &&
                (list.data.items.length ? (
                    <ul className="mt-4 border-t border-line" aria-label={tab + " reminders"}>
                        {list.data.items.map((r) => (
                            <ReminderRow key={r.id} r={r} page={page} workspace={workspace} />
                        ))}
                    </ul>
                ) : tab === "Deleted" ? (
                    <p className="mt-6 text-sm text-muted">
                        Nothing was deleted in the last 90 days.
                    </p>
                ) : (
                    <RemindersEmpty start={page.create} />
                ))}
            {page.dialog && (
                <ReminderDialog
                    workspace={workspace}
                    start={page.dialog.start}
                    editing={page.dialog.editing}
                    close={page.close}
                />
            )}
        </div>
    )
}
