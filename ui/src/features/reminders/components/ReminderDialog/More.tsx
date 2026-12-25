import { Pill } from "../../../account/components/Notifications/Choices"
import { useProjects } from "../../../projects/useProjects"
import { Advanced } from "../../../settings/SettingsParts"
import type { ReminderForm } from "../../hooks/useReminderForm"

/** What is rarely needed: for Pilot, the projects it looks at. */
export function More({ form, workspace }: { form: ReminderForm; workspace: string }) {
    const { draft, change } = form
    const projects = useProjects(workspace, draft.kind === "pilot")
    if (draft.kind !== "pilot") return null
    return (
        <Advanced className="" defaultOpen={draft.projects.length > 0}>
            <div role="group" aria-label="Projects" className="flex flex-wrap items-center gap-1.5">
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
        </Advanced>
    )
}
