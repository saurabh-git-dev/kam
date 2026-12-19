import type { Settings } from "@kam/api"
import { useState } from "react"
import { Button, Switch } from "@kam/ui"
import { saveBackupsOptions } from "../../../../shared/api/hooks/settings"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { useChange } from "../../hooks/useSettings"
import { Switches } from "../Kit/Lists"
import { saving } from "./runs"

function ScheduleRow(props: {
    name: string
    about: string
    on: boolean
    disabled?: boolean
    onSwitch: (on: boolean) => void
    hours: number
    onHours: (n: number) => void
}) {
    return (
        <div className="grid gap-2 px-4 py-2.75">
            <div className="flex w-full items-center gap-3">
                <span className="min-w-0 flex-1">
                    {props.name}
                    <small className="block text-xs text-muted">{props.about}</small>
                </span>
                <Switch
                    aria-label={props.name + " backups"}
                    checked={props.on}
                    disabled={props.disabled}
                    onCheckedChange={props.onSwitch}
                />
            </div>
            {props.on && (
                <label className="flex items-center gap-2 text-sm font-normal">
                    Every
                    <input
                        className="mt-0 w-20"
                        type="number"
                        min={1}
                        max={168}
                        value={props.hours}
                        onChange={(event) => props.onHours(Number(event.target.value))}
                    />
                    hours
                </label>
            )}
        </div>
    )
}

/** How often, how long backups stay, and the passphrase. Folded away: the defaults suit most. */
export function Schedule({ saved }: { saved: Settings }) {
    const [form, setForm] = useState({ ...saved, passphrase: "" })
    const save = useChange(saveBackupsOptions())
    const set = (next: Partial<typeof form>) => {
        save.reset()
        setForm({ ...form, ...next })
    }
    return (
        <form
            className="grid gap-4"
            onSubmit={(event) => {
                event.preventDefault()
                save.mutate(saving(saved, form))
            }}
        >
            <Switches>
                <ScheduleRow
                    name="Database"
                    about="The whole database, compressed and encrypted."
                    on={form.databaseOn}
                    onSwitch={(databaseOn) => set({ databaseOn })}
                    hours={form.databaseEveryHours}
                    onHours={(databaseEveryHours) => set({ databaseEveryHours })}
                />
                <ScheduleRow
                    name="Files"
                    about={
                        saved.fileStorage ? "New files are copied." : "This server keeps no files."
                    }
                    on={form.filesOn}
                    disabled={!saved.fileStorage && !form.filesOn}
                    onSwitch={(filesOn) => set({ filesOn })}
                    hours={form.filesEveryHours}
                    onHours={(filesEveryHours) => set({ filesEveryHours })}
                />
            </Switches>
            <div className="flex flex-wrap items-end gap-2">
                <label className="max-w-56">
                    Keep database backups
                    <select
                        value={form.keepBy}
                        onChange={(event) =>
                            set({ keepBy: event.target.value as Settings["keepBy"] })
                        }
                    >
                        <option value="days">For a number of days</option>
                        <option value="count">The newest ones</option>
                    </select>
                </label>
                {form.keepBy === "days" ? (
                    <label className="max-w-32">
                        Days
                        <input
                            type="number"
                            min={1}
                            max={3650}
                            value={form.keepDays}
                            onChange={(event) => set({ keepDays: Number(event.target.value) })}
                        />
                    </label>
                ) : (
                    <label className="max-w-32">
                        How many
                        <input
                            type="number"
                            min={1}
                            max={1000}
                            value={form.keepCount}
                            onChange={(event) => set({ keepCount: Number(event.target.value) })}
                        />
                    </label>
                )}
            </div>
            <label className="max-w-md">
                New passphrase
                <input
                    type="password"
                    autoComplete="new-password"
                    minLength={12}
                    value={form.passphrase}
                    placeholder="Leave empty to keep the one you have"
                    onChange={(event) => set({ passphrase: event.target.value })}
                />
                <small className="block text-xs font-normal text-muted">
                    Older backups still need the passphrase they were made with.
                </small>
            </label>
            <div className="flex w-full flex-wrap items-center gap-3">
                <Button type="submit" disabled={save.isPending}>
                    {save.isPending ? "Saving…" : "Save"}
                </Button>
                {save.isSuccess && (
                    <span role="status" className="text-sm text-muted">
                        Saved.
                    </span>
                )}
                <ErrorText error={save.error} />
            </div>
        </form>
    )
}
