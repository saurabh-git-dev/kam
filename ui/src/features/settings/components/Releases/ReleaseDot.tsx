import type { ReleasesAnswer } from "@kam/api"
import { Button, cn } from "@kam/ui"
import { useQuery } from "@tanstack/react-query"
import { lazy, Suspense, useState } from "react"
import { releasesOptions } from "../../../../shared/api/hooks/settings"
import { can, useMe } from "../../../../shared/lib/me"

const ReleaseDialog = lazy(() =>
    import("./ReleaseDialog").then((module) => ({ default: module.ReleaseDialog })),
)

export function releaseLabel(state: ReleasesAnswer | undefined) {
    if (state?.newer) return "A new version is available"
    if (state?.on && state.latest && state.isRelease && !state.failure) return "Up to date"
    return "Version and updates"
}

/** The dot next to "Powered by" in the side menu, for whoever may change the server's settings. Green when a newer
 *  release exists, grey otherwise; it opens what the last check found. */
export function ReleaseDot() {
    const me = useMe()
    const root = can(me.data, "*")
    const releases = useQuery({ ...releasesOptions(), enabled: root })
    const [open, setOpen] = useState(false)
    if (!root) return null
    const label = releaseLabel(releases.data)
    return (
        <>
            <Button
                variant="ghost"
                size="icon-xs"
                title={label}
                aria-label={label}
                onClick={() => setOpen(true)}
            >
                <span
                    data-newer={releases.data?.newer || undefined}
                    className={cn(
                        "size-2 rounded-full",
                        releases.data?.newer ? "bg-emerald-500" : "bg-muted-foreground/50",
                    )}
                />
            </Button>
            {open && (
                <Suspense fallback={null}>
                    <ReleaseDialog onClose={() => setOpen(false)} />
                </Suspense>
            )}
        </>
    )
}
