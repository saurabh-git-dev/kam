import type { ReleasesAnswer } from "@kam/api"
import { Button, Dialog, DialogContent, DialogDescription, DialogTitle } from "@kam/ui"
import { ExternalLink } from "@kam/ui/icons"
import { useQuery } from "@tanstack/react-query"
import { refetchReleasesOptions, releasesOptions } from "../../../../shared/api/hooks/settings"
import { useAction } from "../../../../shared/api/useAction"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { LoadingRows } from "../../../../shared/components/Loading"
import { agoText, dayOnly, fullText } from "../../../../shared/lib/dates"
import { productName } from "../../../../shared/lib/product"

/** What the last look for a newer release found, and a button to look again. It only tells: nothing is installed. */
export function ReleaseDialog({ onClose }: { onClose: () => void }) {
    const releases = useQuery(releasesOptions())
    // Asking again is a read, but it waits on GitHub: the button shows it, and the shown state is read again after it.
    const check = useAction(refetchReleasesOptions(), [releasesOptions().queryKey])
    return (
        <Dialog open onOpenChange={(open) => !open && onClose()}>
            <DialogContent className="max-h-[calc(100dvh-2rem)] gap-3 overflow-y-auto sm:max-w-md">
                <DialogTitle>Version</DialogTitle>
                {releases.data ? (
                    <State state={releases.data} />
                ) : (
                    <LoadingRows label="Reading the version" rows={2} />
                )}
                <ErrorText error={releases.error ?? check.error} />
                <div className="flex justify-end gap-2">
                    <Button variant="outline" onClick={onClose}>
                        Close
                    </Button>
                    {releases.data?.on && (
                        <Button disabled={check.isPending} onClick={() => check.mutate()}>
                            {check.isPending ? "Checking…" : "Check now"}
                        </Button>
                    )}
                </div>
            </DialogContent>
        </Dialog>
    )
}

function State({ state }: { state: ReleasesAnswer }) {
    const { latest, checkedAt } = state
    return (
        <div className="grid gap-3 text-sm">
            <DialogDescription>
                {state.isRelease
                    ? `This server runs ${productName} v${state.running}.`
                    : `This build of ${productName} (${state.running}) is not a release, so it cannot be compared with one.`}
            </DialogDescription>
            {!state.on && (
                <p>
                    Looking for new releases is switched off in this server's settings, with{" "}
                    <code>KAM_RELEASE_CHECK=off</code>.
                </p>
            )}
            {state.on && state.newer && latest && (
                <p className="font-medium">A new version is available.</p>
            )}
            {state.on && !state.newer && state.isRelease && latest && !state.failure && (
                <p className="font-medium">Up to date.</p>
            )}
            {latest && (
                <p>
                    The newest release is v{latest.version}
                    {latest.publishedAt && (
                        <>
                            , published{" "}
                            <time
                                dateTime={latest.publishedAt}
                                title={fullText(latest.publishedAt)}
                            >
                                {dayOnly(latest.publishedAt)}
                            </time>
                        </>
                    )}
                    .{" "}
                    <a
                        href={latest.url}
                        target="_blank"
                        rel="noreferrer"
                        className="inline-flex items-center gap-1 text-accent hover:underline"
                    >
                        See the release on GitHub <ExternalLink size={12} />
                    </a>
                </p>
            )}
            {state.failure && (
                <p role="status" className="text-red-600 dark:text-red-400">
                    The last check failed: {state.failureText}
                </p>
            )}
            <p className="text-xs text-muted">
                {checkedAt ? (
                    <>
                        Last checked{" "}
                        <time dateTime={checkedAt} title={fullText(checkedAt)}>
                            {agoText(checkedAt)}
                        </time>
                        .
                    </>
                ) : (
                    "Not checked yet."
                )}{" "}
                {state.on &&
                    `${productName} looks again when the last look is a week old. It never installs anything itself.`}
            </p>
        </div>
    )
}
