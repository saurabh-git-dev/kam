// The parts of kam the workspace has on, and its brand colour. Every page reads them.
import { queryOptions, useQuery } from "@tanstack/react-query"
import { settingsApi, settingsKeys } from "./settings"

export const featuresKey = settingsKeys.of("/features")

export const featuresOptions = () =>
    queryOptions({
        queryKey: featuresKey,
        queryFn: ({ signal }) => settingsApi.showFeatures({ signal }),
        staleTime: 60_000,
    })

export const useFeatures = (enabled = true) => useQuery({ ...featuresOptions(), enabled })
