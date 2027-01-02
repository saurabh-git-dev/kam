// The parts of kam the workspace has on, its brand colour, and what new people and new projects start with. Every
// page reads the features; the settings client loads only when something is asked for, so the first screen stays small.
import type { SaveDefaultsInput, SaveFeaturesInput } from "@kam/api"
import { mutationOptions, queryOptions, useQuery } from "@tanstack/react-query"

const settings = async () => (await import("./settings")).settingsApi

export const featureKeys = {
    features: ["settings", "/features"] as const,
    defaults: ["settings", "/defaults"] as const,
    presets: ["settings", "/project-presets"] as const,
}

/** Read by every page, so everyone who signed in may read it. */
export const featuresOptions = () =>
    queryOptions({
        queryKey: featureKeys.features,
        queryFn: async ({ signal }) => (await settings()).showFeatures({ signal }),
        staleTime: 60_000,
    })

export const useFeatures = (enabled = true) => useQuery({ ...featuresOptions(), enabled })

export const saveFeaturesOptions = () =>
    mutationOptions({
        mutationFn: async (body: SaveFeaturesInput) => (await settings()).saveFeatures({ body }),
    })

/** Sets the brand colour as #rrggbb; "" takes it back to kam's own. */
export const setBrandColorOptions = () =>
    mutationOptions({
        mutationFn: async (color: string) => (await settings()).setBrandColor({ body: { color } }),
    })

export const defaultsOptions = () =>
    queryOptions({
        queryKey: featureKeys.defaults,
        queryFn: async ({ signal }) => (await settings()).showDefaults({ signal }),
    })

/** The presets a new project can start from, for everyone who may make a project. */
export const projectPresetsOptions = () =>
    queryOptions({
        queryKey: featureKeys.presets,
        queryFn: async ({ signal }) => (await settings()).showProjectPresets({ signal }),
    })

export const saveDefaultsOptions = () =>
    mutationOptions({
        mutationFn: async (body: SaveDefaultsInput) => (await settings()).saveDefaults({ body }),
    })
