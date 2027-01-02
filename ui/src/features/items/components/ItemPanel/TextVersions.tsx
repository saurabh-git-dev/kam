import {
    Button,
    Dialog,
    DialogBody,
    DialogContent,
    DialogDescription,
    DialogHeader,
    DialogTitle,
} from "@kam/ui"
import { useQuery } from "@tanstack/react-query"
import type { ReactNode } from "react"
import { textVersionsOptions } from "../../../../shared/api/hooks/items"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { withoutFilesText } from "../../../../shared/editor/filesText"
import { Markdown } from "../../../../shared/editor/Markdown"
import { DateText } from "../../../../shared/components/DateText"

export function VersionList({
    url,
    comment,
    pilot,
    restore,
    busy = false,
}: {
    url: string
    comment?: number
    /** The comment is an answer from Pilot. */
    pilot?: boolean
    restore?: (body: string) => void
    busy?: boolean
}) {
    const versions = useQuery(textVersionsOptions(url, comment))
    if (versions.error) return <ErrorText error={versions.error} />
    if (!versions.data) return <p className="text-sm text-ink-faint">Loading…</p>
    if (!versions.data.length) return <p className="text-sm text-ink-faint">No saved versions.</p>
    return (
        <ol className="grid gap-3">
            {versions.data.map((one, index) => (
                <li key={one.version} className="rounded-lg border border-line p-3">
                    <p className="mb-2 flex items-center gap-2 text-xs text-ink-faint">
                        <span className="font-semibold text-ink">Version {one.version}</span>
                        {one.editor} · <DateText at={one.editedAt} />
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
                        <Markdown text={withoutFilesText(one.body)} pilot={pilot} />
                    </div>
                </li>
            ))}
        </ol>
    )
}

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
            <DialogContent size="lg">
                <DialogHeader>
                    <DialogTitle>{title}</DialogTitle>
                    {about && <DialogDescription>{about}</DialogDescription>}
                </DialogHeader>
                <DialogBody>{children}</DialogBody>
            </DialogContent>
        </Dialog>
    )
}
