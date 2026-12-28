import type { RulesInput } from "@kam/api"
import { mutationOptions, queryOptions } from "@tanstack/react-query"
import { pilotApi, pilotSettingsKeys } from "./pilot"

/** The team's rules for Pilot: its places, the highest project mode, the limits, memory and the small numbers. */
export const pilotRulesOptions = () =>
    queryOptions({
        queryKey: pilotSettingsKeys.rules(),
        queryFn: ({ signal }) => pilotApi.pilotRules({ signal }),
    })

export const savePilotRulesOptions = () =>
    mutationOptions({ mutationFn: (body: RulesInput) => pilotApi.savePilotRules({ body }) })
