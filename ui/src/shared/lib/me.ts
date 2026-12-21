import type { ShowMeAnswer } from "@kam/api"
import { useEffect } from "react"
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { authKeys, setTimeZoneOptions, showMeOptions } from "../api/hooks/auth"
import { setDateZone } from "./dates"

export type Me = ShowMeAnswer

/** The signed-in person. Without a session it fails with a Refused of status 401. */
export function useMe() {
    return useQuery(showMeOptions())
}

export const browserTimeZone = () => Intl.DateTimeFormat().resolvedOptions().timeZone || ""

let triedTimeZone = false

/** Fills in the time zone from the browser the first time, so reminders come on the person's own day. Once per page
 * load: a zone the server does not know is not sent again on every refetch. */
export function useBrowserTimeZone(me: Me | undefined) {
    const client = useQueryClient()
    const { mutate: saveZone } = useMutation({
        ...setTimeZoneOptions(),
        onSuccess: (saved) =>
            client.setQueryData<Me>(
                authKeys.me(),
                (old) => old && { ...old, timeZone: saved.timeZone },
            ),
    })
    // Set while rendering, before the pages below write any date.
    setDateZone(me?.timeZone)
    useEffect(() => {
        const zone = browserTimeZone()
        if (!me || me.timeZone || !zone || triedTimeZone) return
        triedTimeZone = true
        saveZone(zone)
    }, [me, saveZone])
}

const setupSteps = ["team", "email", "project", "people"] as const
export type SetupStep = (typeof setupSteps)[number]

/** The step of setting up a new kam that Root is at, if any. The server only tells Root. */
export const atSetupStep = (me: Me | undefined): SetupStep | undefined =>
    setupSteps.find((step) => step === me?.onboarding)

// The server decides. This only keeps buttons that would be refused out of sight.
export const can = (me: Me | undefined, permission: string) =>
    !!me && (me.permissions.includes("*") || me.permissions.includes(permission))

export const covers = (me: Me | undefined, permissions: string[]) =>
    permissions.every((one) => can(me, one))
