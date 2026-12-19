import type { RolesRow, ShowRulesAnswer } from "@kam/api"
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
    saveRulesOptions,
    settingsKeys,
    showRulesOptions,
} from "../../../shared/api/hooks/settings"
import { can, useMe } from "../../../shared/lib/me"

// What the pages of the settings share: the roles, the rules, and how a change is saved.

export type Role = RolesRow
export type Rules = ShowRulesAnswer

export const useRoles = () => useQuery(listRolesOptions())

/** The name of an kam role, for a list. */
export const roleName = (roles: Role[] | undefined, id: string) =>
    roles?.find((one) => one.kind === "instance" && one.id === id)?.name ?? id

// A change of roles can also change what you may do yourself, and which accounts are marked.
const settingsReads = [settingsKeys.all, authKeys.me(), markedAccountsOptions().queryKey]

/** Saves a change, one of the mutations of shared/api/hooks/settings, and reads everything on these pages again. */
export const useChange = <T, V>(
    options: UseMutationOptions<T, Error, V>,
    onDone?: (answer: T) => void,
) => useAction(options, settingsReads, onDone)

/** The changes of one dialog as one: busy while one runs, with the error of the last one. */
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

/** The rules of this kam. Only for people with every permission. */
export function useRules() {
    const me = useMe()
    const rules = useQuery({ ...showRulesOptions(), enabled: can(me.data, "*") })
    const change = useChange(saveRulesOptions())
    return {
        rules,
        change,
        set: (next: Partial<Rules>) => change.mutate({ ...rules.data, ...next }),
    }
}

export function fieldsOf(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    return Object.fromEntries(new FormData(event.currentTarget)) as Record<string, string>
}

export const count = (number: number, one: string, many: string) =>
    number + " " + (number === 1 ? one : many)
