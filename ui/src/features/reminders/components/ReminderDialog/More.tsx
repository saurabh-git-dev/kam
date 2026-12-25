import { useQuery } from "@tanstack/react-query"
import { Label } from "@kam/ui"
import { timeZonesOptions } from "../../../../shared/api/hooks/auth"
import { Pill } from "../../../account/components/Notifications/Choices"
import { useProjects } from "../../../projects/useProjects"
import { Advanced } from "../../../settings/SettingsParts"
import type { ReminderForm } from "../../hooks/useReminderForm"

const field = "rounded-md border border-line bg-canvas px-2 py-1"

/** What is rarely needed: its own time zone, a last date, and for Pilot the projects it looks at. */
export function More({ form, workspace }: { form: ReminderForm; workspace: string }) {
    const { draft, change } = form
    const zones = useQuery({ ...timeZonesOptions(), staleTime: Infinity })
    const projects = useProjects(workspace, draft.kind === "pilot")
    const open = !!draft.timeZone || !!draft.endsOn || draft.projects.length > 0
    return (
        <Advanced className="" defaultOpen={open}>
            <Label className="flex flex-wrap items-center gap-2 font-normal">
                Time zone
                <input
                    list="reminder-zones"
                    className={field + " w-56"}
                    placeholder="Yours"
                    value={draft.timeZone.replaceAll("_", " ")}
                    onChange={(e) =>
                        change({ timeZone: e.target.value.trim().replaceAll(" ", "_") })
                    }
                />
                <datalist id="reminder-zones">
                    {zones.data?.map((one) => (
                        <option key={one} value={one.replaceAll("_", " ")}>
                            {one.replaceAll("_", " ")}
                        </option>
                    ))}
                </datalist>
            </Label>
            <Label className="flex flex-wrap items-center gap-2 font-normal">
                Last date
                <input
                    type="date"
                    className={field}
                    value={draft.endsOn}
                    onChange={(e) => change({ endsOn: e.target.value })}
                />
            </Label>
            {draft.kind === "pilot" && (
                <div
                    role="group"
                    aria-label="Projects"
                    className="flex flex-wrap items-center gap-1.5"
                >
                    <span className="text-sm">Projects</span>
                    <Pill
                        on={!draft.projects.length}
                        disabled={false}
                        onClick={() => change({ projects: [] })}
                    >
                        All I can open
                    </Pill>
                    {projects.data
                        ?.filter((one) => !one.archivedAt)
                        .map((one) => {
                            const on = draft.projects.includes(one.key)
                            return (
                                <Pill
                                    key={one.key}
                                    on={on}
                                    disabled={false}
                                    onClick={() =>
                                        change({
                                            projects: on
                                                ? draft.projects.filter((key) => key !== one.key)
                                                : [...draft.projects, one.key],
                                        })
                                    }
                                >
                                    {one.name}
                                </Pill>
                            )
                        })}
                </div>
            )}
        </Advanced>
    )
}
