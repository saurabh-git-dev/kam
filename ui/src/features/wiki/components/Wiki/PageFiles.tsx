import { ErrorText } from "../../../../shared/components/ErrorText"
import { Attachments } from "../../../../shared/files/Attachments"
import type { WikiState } from "../../hooks/useWiki"

/** The files of a page beside it where there is room, and below it where there is not. */
export function PageFiles({ wiki }: { wiki: WikiState }) {
    const { files, change } = wiki
    return (
        <aside
            className="px-6 pb-10 text-[13px] [&_h3]:mb-2 [&_h3]:flex [&_h3]:items-center [&_h3]:gap-1.5 [&_h3]:text-sm [&_h3]:font-semibold [&_h3_small]:rounded-sm [&_h3_small]:bg-soft [&_h3_small]:px-1.25 [&_h3_small]:text-muted-foreground [&_section>p]:mb-2 [&_section>p]:text-xs [&_section>p]:text-muted-foreground"
            aria-label="Files on this page"
        >
            <div className="mt-5 border-t border-line pt-4">
                <Attachments
                    files={files.data ?? []}
                    base="/api/v1/files/"
                    canEdit={!!wiki.index.data?.canEdit}
                    busy={change.isPending}
                    compact
                    versions
                    upload={(add) => change.mutate({ add })}
                    remove={(remove) => change.mutate({ remove })}
                />
                <ErrorText error={change.error} />
            </div>
        </aside>
    )
}
