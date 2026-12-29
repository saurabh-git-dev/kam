// The sub sessions of a session of Pilot: how each stands, and what a person may do with one.
import { queryOptions } from "@tanstack/react-query"
import { slow } from "../client"
import { pilotApi } from "./pilot"
import { pilotKeys } from "./pilotKeys"

/** The sub sessions and collectors of one session, oldest first. */
export const subSessionsOptions = (workspace: string, chat: string) =>
    queryOptions({
        queryKey: pilotKeys.subs(workspace, chat),
        queryFn: async ({ signal }) =>
            (await pilotApi.listSubSessions({ session: chat }, { signal })).items,
    })

/** Gives a sub session that ended badly its task once more. */
export const runSubAgain = (sub: string) => pilotApi.runSubAgain({ session: sub }, slow())
