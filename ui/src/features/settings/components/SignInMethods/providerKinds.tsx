import type { SignInProvider } from "@kam/api"
import { DialogSection } from "@kam/ui"
import { Clock, Lock, Network, UserRound } from "@kam/ui/icons"
import type { ReactNode } from "react"
import type { ProviderForm } from "../../hooks/useEditProvider"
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

export function newProvider(kind: string): SignInProvider {
    const { name, open } = signIn(kind)!
    return {
        ...emptyProvider,
        kind: kind as SignInProvider["kind"],
        name: open ? "" : name,
        syncRoles: !!open,
    }
}

export const providerTabs = [
    {
        value: "connection",
        label: "Connection",
        icon: <Network />,
        about: "The app at the provider that people sign in through.",
    },
    {
        value: "roles",
        label: "Roles and names",
        step: "Roles",
        icon: <UserRound />,
        about: "What the provider says about a person, and the role it gives them here.",
    },
    {
        value: "access",
        label: "Who gets in",
        step: "Access",
        icon: <Lock />,
        about: "Who may sign in this way, and whether new people get an account.",
    },
    {
        value: "sessions",
        label: "Sessions",
        icon: <Clock />,
        about: "Whether a sign-in follows the provider’s session, and what signing out does.",
    },
]

/** Every tab stays in the form while hidden, so saving sends all of them. A saved provider heads each with its name. */
export function Group({
    tab,
    form,
    children,
}: {
    tab: string
    form: Pick<ProviderForm, "id" | "tab">
    children: ReactNode
}) {
    const about = providerTabs.find((one) => one.value === tab)!
    if (form.id)
        return (
            <DialogSection
                data-tab={tab}
                hidden={tab !== form.tab}
                title={about.label}
                description={about.about}
                className="content-start"
            >
                {children}
            </DialogSection>
        )
    return (
        <section
            data-tab={tab}
            aria-label={about.label}
            hidden={tab !== form.tab}
            className="grid content-start gap-4"
        >
            {children}
        </section>
    )
}
