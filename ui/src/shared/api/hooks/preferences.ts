// The signed-in person's preferences: what counts for them, their own choices and the workspace's defaults.
import { PeopleApi, type ChangePreferencesInput } from "@kam/api"
import { mutationOptions, queryOptions, useQuery } from "@tanstack/react-query"
import { configuration } from "../client"
import { useAction } from "../useAction"

export const peopleApi = /* @__PURE__ */ new PeopleApi(configuration)

export const preferencesKey = ["me", "preferences"] as const

export const preferencesOptions = () =>
    queryOptions({
        queryKey: preferencesKey,
        queryFn: ({ signal }) => peopleApi.showPreferences({ signal }),
        staleTime: Infinity,
    })

export const usePreferences = (enabled = true) => useQuery({ ...preferencesOptions(), enabled })

/** Merges the sections given into the person's own preferences. */
export const useSavePreferences = () =>
    useAction(
        mutationOptions({
            mutationFn: (body: ChangePreferencesInput) => peopleApi.changePreferences({ body }),
        }),
        [preferencesKey],
    )
