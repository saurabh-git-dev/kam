import type { SignInProvider } from "@kam/api"
import type { ProviderForm } from "../../hooks/useEditProvider"
import { useRoles } from "../../hooks/useSettings"
import { SwitchRow } from "../Kit/Inputs"
import { signIn } from "../../../../providers/registry"
import { Group } from "./providerKinds"
import { productName } from "../../../../shared/lib/product"

/** Who may get in through the provider: new accounts, and the roles that must link it. */
export function AccessTab({ provider, form }: { provider: SignInProvider; form: ProviderForm }) {
    const kind = signIn(provider.kind)!
    const allRoles = useRoles()
    const { switches, hasRole, requiredRoles, setRequiredRoles } = form
    return (
        <Group tab="access" shown={form.tab}>
            <SwitchRow
                name="Create accounts"
                about={
                    hasRole
                        ? `For people new to ${productName}.`
                        : "Give them a role in Roles and names first."
                }
                checked={switches.createPeople && hasRole}
                disabled={!hasRole}
                onChange={(createPeople) => form.turn({ createPeople })}
            />
            <div role="group" aria-labelledby="required-for" className="grid gap-1">
                <span id="required-for" className="text-sm font-medium">
                    Required for{" "}
                    <small className="font-normal text-muted">
                        (they link it before using {productName})
                    </small>
                </span>
                <div className="flex flex-wrap gap-x-4 gap-y-1">
                    {(allRoles.data ?? [])
                        .filter((one) => one.kind === "instance" && one.id !== "root")
                        .map((one) => (
                            <label key={one.id} className="flex items-center gap-2 font-normal">
                                <input
                                    type="checkbox"
                                    className="m-0 w-auto"
                                    checked={requiredRoles.includes(one.id)}
                                    onChange={(event) =>
                                        setRequiredRoles(
                                            event.target.checked
                                                ? [...requiredRoles, one.id]
                                                : requiredRoles.filter((id) => id !== one.id),
                                        )
                                    }
                                />
                                {one.name}
                            </label>
                        ))}
                </div>
            </div>
            {!form.open &&
                switches.createPeople &&
                hasRole &&
                !form.from.trim() &&
                !!form.fallback && (
                    <p role="status" className="text-sm text-amber-600 dark:text-amber-400">
                        Anyone with a {kind.name} account can get in with the default role. Enter{" "}
                        {kind.from.toLowerCase()} to limit it.
                    </p>
                )}
        </Group>
    )
}

/** How the session in kam follows the one at an OpenID Connect provider. */
export function SessionsTab({ form }: { form: ProviderForm }) {
    return (
        <Group tab="sessions" shown={form.tab}>
            <SwitchRow
                name="Follow the provider’s session"
                about={`Using ${productName} keeps it alive. When it ends there, ${productName} signs out within 15 minutes.`}
                checked={form.switches.followSession}
                onChange={(followSession) => form.turn({ followSession })}
            />
            <SwitchRow
                name="Sign out there too"
                about={`Signing out of ${productName} offers to sign out at the provider as well.`}
                checked={form.switches.signOutThere}
                onChange={(signOutThere) => form.turn({ signOutThere })}
            />
        </Group>
    )
}
