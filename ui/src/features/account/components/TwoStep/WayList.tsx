import type { TwoStepAnswer } from "@kam/api"
import { Badge, Button } from "@kam/ui"
import { ArrowUp, Trash2 } from "@kam/ui/icons"
import { dayOnly } from "../../../../shared/lib/dates"
import type { TwoStepSettingsState } from "../../hooks/useTwoStepSettings"
import { ways, type StepKind } from "./ways"
import { IconAction } from "../../../settings/SettingsParts"

/** The second steps someone has or may add, each with what can be done with it. */
export function WayList({ data, state }: { data: TwoStepAnswer; state: TwoStepSettingsState }) {
    const { on, allowed, usable, address, passkeys } = data
    const has = { app: data.app, email: data.email, passkey: passkeys.length > 0 }
    const shown = (["passkey", "app", "email"] as const).filter(
        (kind) => allowed.includes(kind) || has[kind],
    )
    const note = (kind: StepKind) => {
        if (!allowed.includes(kind)) return "Switched off for everyone, so it does not work now."
        if (kind === "email") return "A code to " + address + "."
        return ways[kind].about
    }
    const { setTodo, prefer } = state
    return (
        <ul aria-label="Second steps" className="divide-y rounded-xl border bg-panel">
            {shown.map((kind) => {
                const { name, Icon } = ways[kind]
                const first = usable.length > 1 && usable[0] === kind
                return (
                    <li key={kind} className="px-4 py-3">
                        <div className="flex flex-wrap items-center gap-x-3 gap-y-2">
                            <Icon className="shrink-0 text-accent" size={18} aria-hidden />
                            <div className="min-w-40 flex-1">
                                <div className="flex flex-wrap items-center gap-2">
                                    <strong>{name}</strong>
                                    {has[kind] && <Badge variant="secondary">Added</Badge>}
                                    {first && <Badge variant="outline">Asked for first</Badge>}
                                </div>
                                <p className="text-muted">{note(kind)}</p>
                            </div>
                            <div className="flex items-center gap-1">
                                {usable.length > 1 && usable.includes(kind) && !first && (
                                    <IconAction
                                        label="Ask for this first"
                                        disabled={prefer.isPending}
                                        onClick={() => prefer.mutate({ kind })}
                                    >
                                        <ArrowUp />
                                    </IconAction>
                                )}
                                {has[kind] && kind !== "passkey" && (
                                    <IconAction
                                        label={"Remove " + name}
                                        onClick={() => setTodo({ remove: kind, name })}
                                    >
                                        <Trash2 />
                                    </IconAction>
                                )}
                                {allowed.includes(kind) && (!has[kind] || kind === "passkey") && (
                                    <Button
                                        variant={on ? "outline" : "default"}
                                        size="sm"
                                        onClick={() => setTodo({ add: kind })}
                                    >
                                        {has[kind] ? "Add another" : "Add"}
                                    </Button>
                                )}
                            </div>
                        </div>
                        {kind === "passkey" && passkeys.length > 0 && (
                            <ul aria-label="Passkeys" className="mt-2 grid gap-1 pl-7.5">
                                {passkeys.map((key) => (
                                    <li key={key.id} className="flex items-center gap-3">
                                        <span className="min-w-0 flex-1 truncate">
                                            {key.name}
                                            <span className="text-muted">
                                                {" · "}
                                                {key.usedAt
                                                    ? "used " + dayOnly(key.usedAt)
                                                    : "added " + dayOnly(key.createdAt)}
                                            </span>
                                        </span>
                                        <IconAction
                                            label={"Remove " + key.name}
                                            onClick={() =>
                                                setTodo({
                                                    remove: "passkey",
                                                    id: key.id,
                                                    name: key.name,
                                                })
                                            }
                                        >
                                            <Trash2 />
                                        </IconAction>
                                    </li>
                                ))}
                            </ul>
                        )}
                    </li>
                )
            })}
        </ul>
    )
}
