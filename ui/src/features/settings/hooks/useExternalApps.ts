import type { ExternalApps } from "@kam/api"
import { useQuery } from "@tanstack/react-query"
import {
    saveExternalAppsOptions,
    showExternalAppsOptions,
} from "../../../shared/api/hooks/externalApps"
import { useSettingsChange } from "./useSettingsChange"

/** The switches for what people may connect themselves; a change saves only the switch it names. */
export function useExternalApps() {
    const apps = useQuery(showExternalAppsOptions())
    const change = useSettingsChange(saveExternalAppsOptions())
    return { apps, change, set: (next: Partial<ExternalApps>) => change.mutate(next) }
}
