// The parts of kam the workspace has on, its brand colour, and what new people and new projects start with.
import type { SaveDefaultsInput, SaveFeaturesInput } from "@kam/api"
import { mutationOptions, queryOptions } from "@tanstack/react-query"
import { settingsApi } from "./settings"

export const featureKeys = {
    features: ["features"] as const,
    defaults: ["settings", "/defaults"] as const,
    presets: ["settings", "/project-presets"] as const,
}

/** Read by every page, so everyone who signed in may read it. */
export const featuresOptions = () =>
    queryOptions({
        queryKey: featureKeys.features,
        queryFn: ({ signal }) => settingsApi.showFeatures({ signal }),
        staleTime: 5 * 60_000,
    })

export const saveFeaturesOptions = () =>
    mutationOptions({
        mutationFn: (body: SaveFeaturesInput) => settingsApi.saveFeatures({ body }),
    })

/** Sets the brand colour as #rrggbb; "" takes it back to kam's own. */
export const setBrandColorOptions = () =>
    mutationOptions({
        mutationFn: (color: string) => settingsApi.setBrandColor({ body: { color } }),
    })

export const defaultsOptions = () =>
    queryOptions({
        queryKey: featureKeys.defaults,
        queryFn: ({ signal }) => settingsApi.showDefaults({ signal }),
    })

/** The presets a new project can start from, for everyone who may make a project. */
export const projectPresetsOptions = () =>
    queryOptions({
        queryKey: featureKeys.presets,
        queryFn: ({ signal }) => settingsApi.showProjectPresets({ signal }),
    })

export const saveDefaultsOptions = () =>
    mutationOptions({
        mutationFn: (body: SaveDefaultsInput) => settingsApi.saveDefaults({ body }),
    })
