// Helpers for the tests of the settings pages: a signed-in person, the roles, and the page around them.
import type { RolesRow, ShowMeAnswer } from "@kam/api"
import { QueryClient, QueryClientProvider, type QueryKey } from "@tanstack/react-query"
import { render } from "@testing-library/react"
import type { ReactNode } from "react"
import { Popup } from "./components/Kit/Dialog"
import { authKeys } from "../../shared/api/hooks/auth"
import {
    integrationErrorsOptions,
    pausedSignInOptions,
    settingsKeys,
} from "../../shared/api/hooks/settings"
import { productName } from "../../shared/lib/product"

export const meOf = (permissions: string[] = ["*"], change: Partial<ShowMeAnswer> = {}) =>
    ({
        instance: "Acme",
        email: "ada@example.com",
        id: "p1",
        mustLink: false,
        name: "Ada",
        permissions,
        role: permissions.includes("*") ? "root" : "admin",
        signOutAt: "",
        timeZone: "Europe/Berlin",
        ...change,
    }) as ShowMeAnswer

export const rolesOf = (): RolesRow[] => [
    {
        kind: "instance",
        id: "root",
        name: "Root",
        about: "",
        fixed: true,
        permissions: ["*"],
        people: 1,
    },
    {
        kind: "instance",
        id: "admin",
        name: "Admin",
        about: `Runs ${productName}`,
        fixed: false,
        permissions: ["people.manage", "roles.manage"],
        people: 2,
    },
    {
        kind: "instance",
        id: "member",
        name: "Member",
        about: "",
        fixed: true,
        permissions: [],
        people: 5,
    },
    {
        kind: "project",
        id: "editor",
        name: "Editor",
        about: "",
        fixed: false,
        permissions: ["project.read", "items.write"],
        people: 3,
    },
]

/** Renders a part of the settings, with answers already known for the given queries. */
export function renderSettings(
    ui: ReactNode,
    { me = meOf(), known = [] }: { me?: ShowMeAnswer; known?: [QueryKey, unknown][] } = {},
) {
    const client = new QueryClient({
        defaultOptions: {
            queries: { retry: false, staleTime: Infinity },
            mutations: { retry: false },
        },
    })
    client.setQueryData(authKeys.me(), me)
    client.setQueryData(settingsKeys.of("/roles"), rolesOf())
    client.setQueryData(integrationErrorsOptions().queryKey, [])
    client.setQueryData(pausedSignInOptions().queryKey, [])
    for (const [key, value] of known) client.setQueryData(key, value)
    return {
        client,
        ...render(<QueryClientProvider client={client}>{ui}</QueryClientProvider>),
    }
}

/** A part that lives in a dialog, open. Query it with { hidden: true }: jsdom has no Popover API. */
export const inPopup = (ui: ReactNode) => (
    <Popup value={true} onClose={() => {}}>
        {() => ui}
    </Popup>
)
