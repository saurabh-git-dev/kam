// The person's own preferences, kept on their account so every device gets them. The answer holds what counts
// (their choices over the workspace's defaults), what they chose themselves and the defaults.
import { PeopleApi, type ChangePreferencesInput, type Preferences } from "@kam/api"
import { mutationOptions, queryOptions, useQuery } from "@tanstack/react-query"
import { configuration } from "../client"
import { useAction } from "../useAction"
import { preferencesKeys } from "./preferencesKeys"

export const peopleApi = /* @__PURE__ */ new PeopleApi(configuration)

export { preferencesKeys }

export const preferencesOptions = () =>
    queryOptions({
        queryKey: preferencesKeys.mine,
        queryFn: ({ signal }) => peopleApi.showPreferences({ signal }),
        staleTime: 5 * 60_000,
    })

/** Merges the change into the person's own preferences; reset takes dotted paths back to the default. */
export const changePreferencesOptions = () =>
    mutationOptions({
        mutationFn: (body: ChangePreferencesInput) => peopleApi.changePreferences({ body }),
    })

/** The answer itself, for what reads the preferences without changing them, such as the page's start-up. */
export const usePreferencesQuery = (enabled = true) =>
    useQuery({ ...preferencesOptions(), enabled })

/** Merges the sections given into the person's own preferences. */
export const useSavePreferences = () =>
    useAction(changePreferencesOptions(), [preferencesKeys.mine])

/** The person's preferences, and one change to them that reads them again when it worked. */
export function usePreferences() {
    const query = usePreferencesQuery()
    const change = useSavePreferences()
    return {
        /** What counts: the person's own choices over the workspace's defaults. */
        preferences: query.data?.preferences,
        own: query.data?.own,
        defaults: query.data?.defaults,
        loading: query.isPending,
        error: query.error ?? change.error,
        saving: change.isPending,
        change: (patch: Preferences) => change.mutate(patch),
        reset: (...paths: string[]) => change.mutate({ reset: paths }),
    }
}
