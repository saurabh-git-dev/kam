// The parts of kam the workspace has on, and its brand colour. Every page reads them; the settings client loads only
// when they are asked for, so the first screen stays small.
import { queryOptions, useQuery } from "@tanstack/react-query"

export const featuresKey = ["settings", "/features"] as const

export const featuresOptions = () =>
    queryOptions({
        queryKey: featuresKey,
        queryFn: async ({ signal }) =>
            (await import("./settings")).settingsApi.showFeatures({ signal }),
        staleTime: 60_000,
    })

export const useFeatures = (enabled = true) => useQuery({ ...featuresOptions(), enabled })
