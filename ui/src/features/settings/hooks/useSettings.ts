import type { ExternalApps, RolesRow, ShowRulesAnswer } from "@kam/api"
import type { FormEvent } from "react"
import {
    useQuery,
    type MutateOptions,
    type UseMutationOptions,
    type UseMutationResult,
} from "@tanstack/react-query"
import { useAction } from "../../../shared/api/useAction"
import { authKeys } from "../../../shared/api/hooks/auth"
import {
    listRolesOptions,
    markedAccountsOptions,
    saveExternalAppsOptions,
    saveRulesOptions,
    settingsKeys,
    showExternalAppsOptions,
    showRulesOptions,
} from "../../../shared/api/hooks/settings"
import { can, useMe } from "../../../shared/lib/me"

export type Role = RolesRow
export type Rules = ShowRulesAnswer

export const useRoles = () => useQuery(listRolesOptions())

export const roleName = (roles: Role[] | undefined, id: string) =>
    roles?.find((one) => one.kind === "instance" && one.id === id)?.name ?? id

// A change of roles can also change what you may do yourself, and which accounts are marked.
const settingsReads = [settingsKeys.all, authKeys.me(), markedAccountsOptions().queryKey]

export const useChange = <T, V>(
    options: UseMutationOptions<T, Error, V>,
    onDone?: (answer: T) => void,
) => useAction(options, settingsReads, onDone)

export function useChanges(
    changes: { isPending: boolean; error: Error | null; reset: () => void }[],
) {
    return {
        isPending: changes.some((one) => one.isPending),
        error: changes.find((one) => one.error)?.error ?? null,
        run<T, V>(
            change: UseMutationResult<T, Error, V>,
            variables: V,
            options?: MutateOptions<T, Error, V>,
        ) {
            for (const one of changes) if (one !== change) one.reset()
            change.mutate(variables, options)
        },
    }
}

/** Only for people who manage sign-in. */
export function useRules() {
    const me = useMe()
    const rules = useQuery({ ...showRulesOptions(), enabled: can(me.data, "signin.manage") })
    const change = useChange(saveRulesOptions())
    return {
        rules,
        change,
        set: (next: Partial<Rules>) => change.mutate({ ...rules.data, ...next }),
    }
}

/** The switches for what people may connect themselves; a change saves only the switch it names. */
export function useExternalApps() {
    const apps = useQuery(showExternalAppsOptions())
    const change = useChange(saveExternalAppsOptions())
    return { apps, change, set: (next: Partial<ExternalApps>) => change.mutate(next) }
}

export function fieldsOf(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    return Object.fromEntries(new FormData(event.currentTarget)) as Record<string, string>
}

export const count = (number: number, one: string, many: string) =>
    number + " " + (number === 1 ? one : many)
