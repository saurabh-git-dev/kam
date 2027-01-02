import type { ReleasesAnswer } from "@kam/api"
import { cn, IconButton } from "@kam/ui"
import { useQuery } from "@tanstack/react-query"
import { lazy, Suspense, useState } from "react"
import { releasesOptions } from "../../../../shared/api/hooks/settings"
import { can, useMe } from "../../../../shared/lib/me"

const ReleaseDialog = lazy(() =>
    import("./ReleaseDialog").then((module) => ({ default: module.ReleaseDialog })),
)

export function releaseLabel(state: ReleasesAnswer | undefined) {
    if (!state) return "Version and updates"
    const running =
        state.running && state.running !== "dev" ? "Version " + state.running : "This version"
    if (state.failure)
        return (
            running +
            ": the last check failed" +
            (state.failureText ? ". " + state.failureText : "")
        )
    if (state.newer && state.latest) return "Version " + state.latest.version + " is available"
    if (state.on && state.latest && state.isRelease) return running + ": up to date"
    return running
}

const dotColour = (state: ReleasesAnswer | undefined) => {
    if (state?.failure) return "bg-warn"
    return state?.newer ? "bg-ok" : "bg-ink-faint/50"
}

/** The dot at the end of "Powered by" in the side bar, for whoever may change the server's settings. Green when a
 *  newer release exists, the warning colour when the last check failed, grey otherwise; it opens what the check found. */
export function ReleaseDot() {
    const me = useMe()
    const root = can(me.data, "*")
    const releases = useQuery({ ...releasesOptions(), enabled: root })
    const [open, setOpen] = useState(false)
    if (!root) return null
    const label = releaseLabel(releases.data)
    return (
        <>
            <IconButton size="xs" label={label} className="ml-auto" onClick={() => setOpen(true)}>
                <span
                    data-newer={releases.data?.newer || undefined}
                    className={cn("size-2 rounded-full", dotColour(releases.data))}
                />
            </IconButton>
            {open && (
                <Suspense fallback={null}>
                    <ReleaseDialog onClose={() => setOpen(false)} />
                </Suspense>
            )}
        </>
    )
}
