// Whether a part of kam is on: the workspace's switch, then the project's own. Screens ask here, never the settings.
import { useFeatures } from "../api/hooks/features"
import { useQuery } from "@tanstack/react-query"
import { listProjectsOptions } from "../api/hooks/projects"

export type FeatureName =
    | "cycles"
    | "modules"
    | "wiki"
    | "scheduleViews"
    | "templates"
    | "customFields"
    | "decisions"
    | "codeLinks"

const workspaceWide = new Set<string>([
    "cycles",
    "modules",
    "wiki",
    "scheduleViews",
    "templates",
    "customFields",
    "decisions",
])

/** Whether each part is on, for a project or, without one, the workspace. On until the switches say otherwise, so
 * nothing blinks out while they load. */
export function useFeatureCheck(projectKey?: string) {
    const features = useFeatures().data
    const projects = useQuery({ ...listProjectsOptions("default"), enabled: !!projectKey }).data
    const off = projectKey
        ? projects?.find((one) => one.key === projectKey)?.featuresOff
        : undefined
    // A part that can't be switched off, undefined, is always on.
    return (name: FeatureName | undefined) =>
        !name ||
        (!(features && workspaceWide.has(name) && !features[name as keyof typeof features]) &&
            !off?.includes(name))
}

export const useFeature = (name: FeatureName, projectKey?: string) =>
    useFeatureCheck(projectKey)(name)

/** The part a board layout belongs to, if it is one that can be switched off. */
export const featureOfLayout = (layout: string): FeatureName | undefined =>
    layout === "calendar" || layout === "timeline" ? "scheduleViews" : undefined
