// The settings page External apps: which apps people may connect to kam themselves.
import type { SaveExternalAppsInput } from "@kam/api"
import { mutationOptions, queryOptions } from "@tanstack/react-query"
import { settingsApi, settingsKeys } from "./settings"

export const showExternalAppsOptions = () =>
    queryOptions({
        queryKey: settingsKeys.of("/external-apps"),
        queryFn: ({ signal }) => settingsApi.showExternalApps({ signal }),
    })

export const saveExternalAppsOptions = () =>
    mutationOptions({
        mutationFn: (body: SaveExternalAppsInput) => settingsApi.saveExternalApps({ body }),
    })
