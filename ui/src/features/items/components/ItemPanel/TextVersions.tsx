import { Button, Dialog, DialogContent, DialogDescription, DialogTitle } from "@kam/ui"
import { useQuery } from "@tanstack/react-query"
import type { ReactNode } from "react"
import { textVersionsOptions } from "../../../../shared/api/hooks/items"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { withoutFilesText } from "../../../../shared/editor/filesText"
import { Markdown } from "../../../../shared/editor/Markdown"
import { agoText, fullText } from "../../../../shared/lib/dates"

/** The versions of the description, or of one comment, newest first. `restore` saves an older one as the newest. */
export function VersionList({
    url,
    comment,
    restore,
    busy = false,
}: {
    url: string
    comment?: number
    restore?: (body: string) => void
    busy?: boolean
}) {
    const versions = useQuery(textVersionsOptions(url, comment))
    if (versions.error) return <ErrorText error={versions.error} />
    if (!versions.data) return <p className="text-sm text-muted">Loading…</p>
    if (!versions.data.length) return <p className="text-sm text-muted">No saved versions.</p>
    return (
        <ol className="grid gap-3">
            {versions.data.map((one, index) => (
                <li key={one.version} className="rounded-lg border border-line p-3">
                    <p className="mb-2 flex items-center gap-2 text-xs text-muted">
                        <span className="font-semibold text-foreground">Version {one.version}</span>
                        {one.editor} ·{" "}
                        <time dateTime={one.editedAt} title={fullText(one.editedAt)}>
                            {agoText(one.editedAt)}
                        </time>
                        {index === 0 && " · current"}
                        {restore && index > 0 && (
                            <Button
                                variant="outline"
                                size="xs"
                                className="ml-auto"
                                disabled={busy}
                                onClick={() => restore(one.body)}
                            >
                                Restore
                            </Button>
                        )}
                    </p>
                    <div className="max-h-60 overflow-auto text-sm">
                        <Markdown text={withoutFilesText(one.body)} />
                    </div>
                </li>
            ))}
        </ol>
    )
}

/** A dialog around the versions, and what else it says. */
export function VersionsDialog({
    title,
    about,
    close,
    children,
}: {
    title: string
    about?: ReactNode
    close: () => void
    children: ReactNode
}) {
    return (
        <Dialog open onOpenChange={(open) => !open && close()}>
            <DialogContent className="max-h-[90dvh] overflow-y-auto sm:max-w-3xl">
                <DialogTitle>{title}</DialogTitle>
                {about && <DialogDescription>{about}</DialogDescription>}
                {children}
            </DialogContent>
        </Dialog>
    )
}
