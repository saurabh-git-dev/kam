import type { ProviderRole, SignInProvider } from "@kam/api"
import { Button } from "@kam/ui"
import { ArrowUp, Plus, Trash2 } from "@kam/ui/icons"
import type { ProviderForm } from "../../hooks/useEditProvider"
import { RoleSelect, SwitchRow } from "../Kit/Inputs"
import { IconAction } from "../Kit/Lists"
import { signIn } from "../../../../providers/registry"
import { Group } from "./providerKinds"
import { productName } from "../../../../shared/lib/product"

/** Which role at the provider gives which role in kam, and whether names and roles follow the provider. */
export function RolesTab({ provider, form }: { provider: SignInProvider; form: ProviderForm }) {
    const kind = signIn(provider.kind)!
    const { roles, setRoles, fallback } = form
    const setRole = (at: number, next: Partial<ProviderRole>) =>
        setRoles(roles.map((one, i) => (i === at ? { ...one, ...next } : one)))
    return (
        <Group tab="roles" shown={form.tab}>
            <p className="text-sm text-muted">
                {roles.length || fallback
                    ? "The first row that matches counts, then the default role."
                    : `Without rows or a default role, you set roles in ${productName}.`}{" "}
                {kind.roles}
            </p>
            {roles.map((row, i) => (
                <div
                    key={i}
                    className="grid grid-cols-[minmax(0,1fr)_auto_auto] items-center gap-2 sm:grid-cols-[minmax(0,1.4fr)_minmax(0,1fr)_auto_auto]"
                >
                    <input
                        aria-label="Role at the provider"
                        className="col-span-full mt-0 sm:col-span-1"
                        value={row.value}
                        placeholder={kind.value}
                        required
                        spellCheck={false}
                        onChange={(event) => setRole(i, { value: event.target.value })}
                    />
                    <RoleSelect
                        label={`Role in ${productName}`}
                        value={row.role}
                        onChange={(role) => setRole(i, { role })}
                    />
                    <IconAction
                        label="Move this row up"
                        disabled={!i}
                        onClick={() =>
                            setRoles([
                                ...roles.slice(0, i - 1),
                                row,
                                roles[i - 1],
                                ...roles.slice(i + 1),
                            ])
                        }
                    >
                        <ArrowUp size={14} />
                    </IconAction>
                    <IconAction
                        label="Remove this row"
                        onClick={() => setRoles(roles.filter((_, at) => at !== i))}
                    >
                        <Trash2 size={14} />
                    </IconAction>
                </div>
            ))}
            <div className="flex flex-wrap items-center gap-3">
                <Button
                    type="button"
                    variant="outline"
                    onClick={() => setRoles([...roles, { value: "", role: "member" }])}
                >
                    <Plus size={14} /> Add row
                </Button>
                <span className="ml-auto text-sm">Default role</span>
                <div className="w-40">
                    <RoleSelect
                        label="Default role"
                        value={fallback}
                        none="None"
                        onChange={form.setFallback}
                    />
                </div>
            </div>
            <SwitchRow
                name="Sync roles"
                about="The table decides at every sign-in. Off: it gives only a first role."
                checked={form.switches.syncRoles}
                onChange={(syncRoles) => form.turn({ syncRoles })}
            />
            <SwitchRow
                name="Sync name"
                about={`The name from the provider replaces the one in ${productName} at every sign-in.`}
                checked={form.switches.syncName}
                onChange={(syncName) => form.turn({ syncName })}
            />
        </Group>
    )
}
