import { useQuery, type UseMutationOptions } from "@tanstack/react-query"
import { codeHostKeys, listCodeHostAccountsOptions } from "../../../shared/api/hooks/codehosts"
import { useAction } from "../../../shared/api/useAction"

export const useCodeHostAccounts = (enabled = true) =>
    useQuery({ ...listCodeHostAccountsOptions(), enabled })

/** A change of a code host or of an account there: it reads the hosts and every item's links again. */
export const useCodeHostChange = <T, V>(options: UseMutationOptions<T, Error, V>) =>
    useAction(options, [codeHostKeys.all, codeHostKeys.development()])
