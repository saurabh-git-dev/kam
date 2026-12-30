import type { ShowRulesAnswer } from "@kam/api"
import { useQuery } from "@tanstack/react-query"
import { saveRulesOptions, showRulesOptions } from "../../../shared/api/hooks/settings"
import { can, useMe } from "../../../shared/lib/me"
import { useSettingsChange } from "./useSettingsChange"

export type Rules = ShowRulesAnswer

/** Only for people who manage sign-in. */
export function useSignInRules() {
    const me = useMe()
    const rules = useQuery({ ...showRulesOptions(), enabled: can(me.data, "signin.manage") })
    const change = useSettingsChange(saveRulesOptions())
    return {
        rules,
        change,
        set: (next: Partial<Rules>) => change.mutate({ ...rules.data, ...next }),
    }
}
