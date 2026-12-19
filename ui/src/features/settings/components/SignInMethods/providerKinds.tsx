import type { SignInProvider } from "@kam/api"
import type { ReactNode } from "react"
import { signIn } from "../../../../providers/registry"

const emptyProvider: Omit<SignInProvider, "kind"> = {
    id: "",
    onlyFrom: "",
    name: "",
    issuer: "",
    clientId: "",
    hasSecret: false,
    scopes: "openid profile email",
    rolesPath: "",
    enabled: true,
    createPeople: false,
    syncRoles: true,
    syncName: false,
    signOutThere: false,
    followSession: true,
    requiredRoles: [],
    people: 0,
    roles: [],
}

/** A new provider of a kind, as the form starts it. */
export function newProvider(kind: string): SignInProvider {
    const { name, open } = signIn(kind)!
    return {
        ...emptyProvider,
        kind: kind as SignInProvider["kind"],
        name: open ? "" : name,
        syncRoles: !!open,
    }
}

/** The tabs of the provider form, in the order a new one goes through them. */
export const providerTabs = [
    { value: "connection", label: "Connection" },
    { value: "roles", label: "Roles and names" },
    { value: "access", label: "Who gets in" },
    { value: "sessions", label: "Sessions" },
]

/** A tab of the provider form. Every tab stays in the form while hidden, so saving sends all of them. */
export function Group({
    tab,
    shown,
    children,
}: {
    tab: string
    shown: string
    children: ReactNode
}) {
    return (
        <section
            data-tab={tab}
            role="tabpanel"
            hidden={tab !== shown}
            className="grid min-h-72 content-start gap-3"
        >
            {children}
        </section>
    )
}
