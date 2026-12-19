import {
    useMutation,
    useQueryClient,
    type QueryKey,
    type UseMutationOptions,
} from "@tanstack/react-query"

/**
 * A change, one of the mutations of shared/api/hooks, that reads the given queries again when it worked. The one way to
 * save something and show the result; onDone runs after the queries are fresh.
 */
export function useAction<T, V>(
    options: UseMutationOptions<T, Error, V>,
    refresh: QueryKey[],
    onDone?: (answer: T, variables: V) => void,
) {
    const client = useQueryClient()
    return useMutation({
        ...options,
        onSuccess: async (answer, variables) => {
            await Promise.all(refresh.map((queryKey) => client.invalidateQueries({ queryKey })))
            onDone?.(answer, variables)
        },
    })
}
