import type { Connection, ConnectionsAnswer } from "@kam/api"
import { X } from "@kam/ui/icons"
import { useAI } from "../../../pilot/useAI"
import { currentWorkspace } from "../../../../shared/lib/batch"
import { IconAction, SwitchRow } from "../../SettingsParts"
import { perPerson } from "./signIns"

type Change = (next: Partial<Connection>) => void

/** The roles and single people who may use a service in Pilot. */
export function Access({
    one,
    about,
    busy,
    change,
}: {
    one: Connection
    about: ConnectionsAnswer
    busy: boolean
    change: Change
}) {
    const others = about.people.filter((person) => !one.people.includes(person.id))
    const toggle = (id: string, on: boolean) =>
        on ? [...one.roles, id] : one.roles.filter((has) => has !== id)
    return (
        <section className="grid gap-2" aria-label="Who may use it">
            <h3 className="font-semibold">Who may use it</h3>
            <small className="text-xs text-muted">
                In Pilot, with their own questions. People with the Root role always may.
            </small>
            <fieldset disabled={busy} className="grid gap-2">
                <legend className="font-medium">Roles</legend>
                <div className="flex flex-wrap gap-x-5 gap-y-2">
                    {about.roles.map((role) => (
                        <label key={role.id} className="flex items-center gap-2">
                            <input
                                type="checkbox"
                                checked={one.roles.includes(role.id)}
                                onChange={(event) =>
                                    change({ roles: toggle(role.id, event.target.checked) })
                                }
                            />
                            {role.name}
                        </label>
                    ))}
                </div>
            </fieldset>
            <fieldset disabled={busy} className="grid gap-2">
                <legend className="font-medium">Single people</legend>
                {one.people.length > 0 && (
                    <ul className="flex flex-wrap gap-2">
                        {one.people.map((id) => {
                            const name =
                                about.people.find((person) => person.id === id)?.name ??
                                "Inactive person"
                            return (
                                <li
                                    key={id}
                                    className="inline-flex items-center gap-1 rounded-full border py-0.5 pr-0.5 pl-3"
                                >
                                    {name}
                                    <IconAction
                                        type="button"
                                        variant="ghost"
                                        label={"Remove " + name}
                                        onClick={() =>
                                            change({
                                                people: one.people.filter((has) => has !== id),
                                            })
                                        }
                                    >
                                        <X />
                                    </IconAction>
                                </li>
                            )
                        })}
                    </ul>
                )}
                {others.length > 0 && (
                    <select
                        aria-label="Add a person"
                        value=""
                        onChange={(event) =>
                            change({ people: [...one.people, event.target.value] })
                        }
                    >
                        <option value="">Add a person…</option>
                        {others.map((person) => (
                            <option key={person.id} value={person.id}>
                                {person.name}
                            </option>
                        ))}
                    </select>
                )}
            </fieldset>
            {!one.roles.length && !one.people.length && <p>Now only Root may use it.</p>}
        </section>
    )
}

/** Whether Pilot uses a service, for answers that everyone reads, and in which projects. */
export function Where({ one, busy, change }: { one: Connection; busy: boolean; change: Change }) {
    const projects = useAI(currentWorkspace()).data?.projects ?? []
    return (
        <section className="grid gap-2" aria-label="Where">
            <h3 className="font-semibold">Where</h3>
            <div className="divide-y divide-line overflow-hidden rounded-xl border border-line bg-panel">
                <SwitchRow
                    name="In use"
                    about="When this is off, Pilot does not know about this service."
                    checked={one.enabled}
                    disabled={busy}
                    onChange={(enabled) => change({ enabled })}
                />
                <SwitchRow
                    name="Fine for everyone"
                    about={
                        perPerson(one.signIn)
                            ? "Not possible when each person signs in, because everyone who can open an item reads an answer in a comment."
                            : "Pilot may also use it for answers in comments, which everyone who can open the item reads. Otherwise only in private chats."
                    }
                    checked={one.forEveryone}
                    disabled={busy || perPerson(one.signIn)}
                    onChange={(forEveryone) => change({ forEveryone })}
                />
                <SwitchRow
                    name="All projects"
                    about="When this is off, choose the projects. A chat can then use this service only if it is limited to those."
                    checked={one.allProjects}
                    disabled={busy}
                    onChange={(allProjects) => change({ allProjects })}
                />
            </div>
            {!one.allProjects && (
                <fieldset disabled={busy} className="grid gap-1">
                    <legend className="font-medium">Projects</legend>
                    {projects.map((project) => (
                        <label key={project.key} className="flex items-center gap-2">
                            <input
                                type="checkbox"
                                checked={one.projects.includes(project.key)}
                                onChange={(event) =>
                                    change({
                                        projects: event.target.checked
                                            ? [...one.projects, project.key]
                                            : one.projects.filter((has) => has !== project.key),
                                    })
                                }
                            />
                            {project.name}
                        </label>
                    ))}
                </fieldset>
            )}
        </section>
    )
}
