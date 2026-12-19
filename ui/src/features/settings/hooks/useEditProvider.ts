import type { ProviderRole, SaveProviderAnswer, SignInProvider } from "@kam/api"
import { useRef, useState, type FormEvent } from "react"
import {
    addProviderOptions,
    removeProviderOptions,
    testProviderOptions,
    updateProviderOptions,
} from "../../../shared/api/hooks/settings"
import { signIn } from "../../../providers/registry"
import { providerTabs } from "../components/SignInMethods/providerKinds"
import { fieldsOf, useChange, useChanges } from "./useSettings"
import { productName } from "../../../shared/lib/product"

type Switches = Pick<
    SignInProvider,
    "enabled" | "createPeople" | "syncRoles" | "syncName" | "signOutThere" | "followSession"
>

/** The form of a sign-in provider: its tabs, what is typed, and saving it with a test. */
export function useEditProvider(provider: SignInProvider) {
    const open = !!signIn(provider.kind)?.open
    const [id, setId] = useState(provider.id)
    const [from, setFrom] = useState(provider.onlyFrom)
    const [name, setName] = useState(provider.name)
    const [switches, setSwitches] = useState<Switches>({
        enabled: provider.enabled,
        createPeople: provider.createPeople,
        syncRoles: provider.syncRoles,
        syncName: provider.syncName,
        signOutThere: provider.signOutThere,
        followSession: provider.followSession,
    })
    const turn = (next: Partial<Switches>) => setSwitches({ ...switches, ...next })
    const [requiredRoles, setRequiredRoles] = useState(provider.requiredRoles)
    // A row without a value matches everyone, so it is the default role, and the rows after it never count.
    const first = provider.roles.findIndex((one) => !one.value)
    const [roles, setRoles] = useState<ProviderRole[]>(
        first < 0 ? provider.roles : provider.roles.slice(0, first),
    )
    const [fallback, setFallback] = useState(first < 0 ? "" : provider.roles[first].role)
    const hasRole = roles.length > 0 || !!fallback
    const [said, setSaid] = useState("")
    const add = useChange(addProviderOptions())
    const update = useChange(updateProviderOptions())
    const test = useChange(testProviderOptions())
    const remove = useChange(removeProviderOptions())
    const change = useChanges([add, update, test, remove])

    // A new provider goes through the tabs in order. A saved one can change any of them and saves them all.
    const steps = providerTabs.filter((one) => open || one.value !== "sessions")
    const [tab, setTab] = useState(steps[0].value)
    const [reached, setReached] = useState(0)
    const at = steps.findIndex((one) => one.value === tab)
    const form = useRef<HTMLFormElement>(null)
    // Shows the first field that is not filled in right, on its tab.
    const valid = (upTo: number) => {
        for (const step of steps.slice(0, upTo + 1)) {
            const wrong = form.current?.querySelector<HTMLInputElement>(
                `[data-tab="${step.value}"] :invalid`,
            )
            if (wrong) {
                setTab(step.value)
                requestAnimationFrame(() => wrong.reportValidity())
                return false
            }
        }
        return true
    }
    const next = () => {
        if (!valid(at)) return
        setTab(steps[at + 1].value)
        setReached(Math.max(reached, at + 1))
    }

    const submit = (event: FormEvent<HTMLFormElement>) => {
        event.preventDefault()
        // Only the save button saves. The last Next turns into it, and its click must not count as a save too.
        const by = (event.nativeEvent as SubmitEvent).submitter
        if (!id && (at < steps.length - 1 || !by?.hasAttribute("data-save"))) {
            if (at < steps.length - 1) next()
            return
        }
        if (!valid(steps.length - 1)) return
        const typed = fieldsOf(event)
        setSaid("")
        const body = {
            name: typed.name,
            issuer: typed.issuer,
            onlyFrom: typed.onlyFrom,
            clientId: typed.clientId,
            secret: typed.secret,
            scopes: typed.scopes,
            rolesPath: typed.rolesPath,
            kind: provider.kind,
            ...switches,
            // Nobody is added without a role.
            createPeople: switches.createPeople && hasRole,
            requiredRoles,
            roles: fallback ? [...roles, { value: "", role: fallback }] : roles,
        }
        const saved = {
            onSuccess: (answer: SaveProviderAnswer) => {
                setId(answer.id)
                setName(typed.name)
                // Not run(): the save stays a success when the test fails.
                test.mutate(answer.id, {
                    onSuccess: () =>
                        setSaid(
                            signIn(provider.kind)?.tested ??
                                `Saved. ${productName} can read the provider’s settings.`,
                        ),
                })
            },
        }
        if (id) change.run(update, { provider: id, body }, saved)
        else change.run(add, body, saved)
    }

    return {
        open,
        id,
        name,
        from,
        setFrom,
        switches,
        turn,
        requiredRoles,
        setRequiredRoles,
        roles,
        setRoles,
        fallback,
        setFallback,
        hasRole,
        said,
        // The error of a save that worked, but whose test did not.
        savedBut: add.isSuccess || update.isSuccess,
        change,
        removeProvider: (onDone: () => void) => change.run(remove, id, { onSuccess: onDone }),
        steps,
        tab,
        setTab,
        reached,
        at,
        form,
        next,
        submit,
    }
}

export type ProviderForm = ReturnType<typeof useEditProvider>
