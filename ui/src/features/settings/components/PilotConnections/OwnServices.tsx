import type { OwnConnection } from "@kam/api"
import { useState } from "react"
import { useQuery } from "@tanstack/react-query"
import { Button } from "@kam/ui"
import {
    leaveConnectionOptions,
    ownConnectionsOptions,
    startConnectionOptions,
} from "../../../../shared/api/hooks/pilot"
import { confirm } from "../../../../shared/lib/confirm"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { currentWorkspace } from "../../../../shared/lib/batch"
import { useAI } from "../../../pilot/useAI"
import { useChanges } from "../../SettingsParts"
import { usePilotConnectionSave } from "../../hooks/usePilotConnectionSave"
import { OwnKey } from "./OwnKey"
import { SignInResult } from "./SignInResult"

const actions = {
    own_key: { on: "Remove key", off: "Enter key", leave: "Remove your key for " },
    other: { on: "Sign out", off: "Sign in", leave: "Sign out of " },
}

/** The services where someone signs in personally, in their own settings. It stays away while there are none. */
export function OwnServices() {
    const [entering, setEntering] = useState("")
    const ai = useAI(currentWorkspace())
    const list = useQuery({ ...ownConnectionsOptions(), enabled: !!ai.data?.enabled })
    const signIn = usePilotConnectionSave(startConnectionOptions())
    const signOut = usePilotConnectionSave(leaveConnectionOptions())
    const save = useChanges([signIn, signOut])
    if (!list.data?.length) return null
    const act = (one: OwnConnection) => {
        const ownKey = one.signIn === "own_key"
        const words = actions[ownKey ? "own_key" : "other"]
        if (one.signedIn)
            confirm({ title: words.leave + one.name + "?", action: words.on, danger: true }, () =>
                save.run(signOut, one.id),
            )
        else if (ownKey) setEntering(entering === one.id ? "" : one.id)
        else save.run(signIn, { connection: one.id, body: {} })
    }
    return (
        <section aria-labelledby="own-services-title">
            <h2 id="own-services-title" className="text-base font-semibold">
                Services for Pilot
            </h2>
            <p className="mt-1 text-muted">
                Sign in, and Pilot can look things up there for you. It uses your sign-in only in
                your own private chats.
            </p>
            <SignInResult />
            <ul className="mt-4 divide-y divide-line rounded-xl border border-line bg-panel">
                {list.data.map((one) => {
                    const words = actions[one.signIn === "own_key" ? "own_key" : "other"]
                    return (
                        <li key={one.id} className="flex flex-wrap items-center gap-3 px-4 py-3">
                            <div className="min-w-48 flex-1">
                                <strong>{one.name}</strong>
                                <p className="break-all text-muted">
                                    {one.allowed
                                        ? one.host
                                        : "You can no longer use this service. You can still sign out."}
                                </p>
                            </div>
                            <Button
                                variant={one.signedIn ? "outline" : "default"}
                                disabled={save.isPending}
                                onClick={() => act(one)}
                            >
                                {one.signedIn ? words.on : words.off}
                            </Button>
                            {entering === one.id && !one.signedIn && <OwnKey one={one} />}
                        </li>
                    )
                })}
            </ul>
            <ErrorText error={save.error} />
        </section>
    )
}
