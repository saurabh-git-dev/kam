import type { Connection, ConnectionChoice, ConnectionTool } from "@kam/api"
import { Button } from "@kam/ui"
import { RefreshCw } from "@kam/ui/icons"
import {
    allowConnectionToolOptions,
    keepConnectionToolOptions,
    loadConnectionOptions,
    startConnectionOptions,
} from "../../../../shared/api/hooks/pilot"
import { confirm } from "../../../../shared/lib/confirm"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { day, SwitchRow } from "../../SettingsParts"
import { usePilotConnectionSave } from "../../hooks/usePilotConnectionSave"
import { OwnKey } from "./OwnKey"
import { effects, perPerson } from "./signIns"
import { productName } from "../../../../shared/lib/product"

type Changes = ReturnType<typeof useToolChanges>

/** The changes of the tools of one service: allowing one, loading them, and signing in to load them. */
export function useToolChanges(one: Connection) {
    return {
        allow: usePilotConnectionSave(allowConnectionToolOptions(one.id)),
        load: usePilotConnectionSave(loadConnectionOptions(one.id)),
        signIn: usePilotConnectionSave(startConnectionOptions()),
    }
}

/** The tools of a service that Pilot may use, and who may use each one. */
export function Tools({
    one,
    roles,
    busy,
    changes: { allow, load, signIn },
}: {
    one: Connection
    roles: ConnectionChoice[]
    busy: boolean
    changes: Changes
}) {
    const waits = perPerson(one.signIn) && !one.signedIn
    return (
        <section className="grid gap-2" aria-label="Tools that Pilot may use">
            <div className="flex flex-wrap items-center gap-3">
                <h3 className="flex-1 font-semibold">Tools that Pilot may use</h3>
                {waits && one.signIn === "personal" && (
                    <Button
                        disabled={signIn.isPending || !one.enabled}
                        onClick={() =>
                            signIn.mutate({ connection: one.id, body: { settings: true } })
                        }
                    >
                        Sign in
                    </Button>
                )}
                {!waits && (
                    <Button
                        variant={one.loadedAt ? "outline" : "default"}
                        disabled={busy}
                        onClick={() => load.mutate()}
                    >
                        <RefreshCw aria-hidden />
                        {load.isPending ? "Loading…" : one.loadedAt ? "Load again" : "Load tools"}
                    </Button>
                )}
            </div>
            {waits && !one.loadedAt && (
                <p>
                    {one.signIn === "own_key"
                        ? `Enter your own key first. Then ${productName} can ask the service for its tools.`
                        : `Sign in yourself first. Then ${productName} can ask the service for its tools.`}
                </p>
            )}
            {waits && one.signIn === "own_key" && <OwnKey one={one} />}
            {one.loadedAt && (
                <small className="text-xs text-muted">
                    Loaded on {day(one.loadedAt)}. New tools stay off, and so do those that changed,
                    until you allow them.
                </small>
            )}
            {one.tools.length > 0 && (
                <ul className="divide-y divide-line overflow-hidden rounded-xl border border-line bg-panel">
                    {one.tools.map((tool) => (
                        <li key={tool.name}>
                            <SwitchRow
                                name={tool.title}
                                about={[tool.problem || effects[tool.effect], tool.about]
                                    .filter(Boolean)
                                    .join(". ")}
                                checked={tool.on}
                                disabled={busy || !!tool.problem || tool.effect === "changes"}
                                onChange={(on) => {
                                    const set = () => allow.mutate({ name: tool.name, on })
                                    if (!on || tool.effect === "reads") return set()
                                    confirm(
                                        {
                                            title: "Allow “" + tool.title + "”?",
                                            about: "This service does not say whether it only reads. Allow it only if you know that it changes nothing.",
                                            action: "Allow",
                                        },
                                        set,
                                    )
                                }}
                            />
                            {tool.on && (
                                <ToolRoles
                                    connection={one.id}
                                    tool={tool}
                                    roles={roles}
                                    busy={busy}
                                />
                            )}
                        </li>
                    ))}
                </ul>
            )}
        </section>
    )
}

/** The roles one tool is kept to. None is everyone who may use the service; Root always may. */
function ToolRoles({
    connection,
    tool,
    roles,
    busy,
}: {
    connection: string
    tool: ConnectionTool
    roles: ConnectionChoice[]
    busy: boolean
}) {
    const keep = usePilotConnectionSave(keepConnectionToolOptions(connection))
    const names = roles.filter((role) => tool.roles.includes(role.id)).map((role) => role.name)
    const set = (id: string, on: boolean) =>
        keep.mutate({
            name: tool.name,
            roles: on ? [...tool.roles, id] : tool.roles.filter((has) => has !== id),
        })
    return (
        <details className="px-3 pb-2 text-sm">
            <summary className="cursor-pointer text-muted">
                Who can use it:{" "}
                {names.length ? names.join(", ") : "everyone who may use this service"}
            </summary>
            <fieldset disabled={busy || keep.isPending} className="mt-2 grid gap-2">
                <legend className="sr-only">Roles that may use {tool.title}</legend>
                <div className="flex flex-wrap gap-x-5 gap-y-2">
                    {roles.map((role) => (
                        <label key={role.id} className="flex items-center gap-2">
                            <input
                                type="checkbox"
                                checked={tool.roles.includes(role.id)}
                                onChange={(event) => set(role.id, event.target.checked)}
                            />
                            {role.name}
                        </label>
                    ))}
                </div>
                <small className="text-muted">
                    With none chosen, everyone who may use this service may use it. A role also
                    needs the service itself, and Root always may. A change counts at once, also for
                    an answer that is under way.
                </small>
            </fieldset>
            <ErrorText error={keep.error} />
        </details>
    )
}
