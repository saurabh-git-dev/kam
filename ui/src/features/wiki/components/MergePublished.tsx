import { useQuery } from "@tanstack/react-query"
import { useState } from "react"
import { wikiKeys } from "../../../shared/api/hooks/wiki"
import { LoadingRows } from "../../../shared/components/Loading"
import { MergeTexts } from "../MergeTexts"
import { loadVersion } from "../WikiVersions"

/** The published text and one that started from an earlier text, side by side. */
export function MergePublished({
    url,
    from,
    to,
    mine,
    busy,
    done,
    cancel,
}: {
    url: string
    from: number
    to: number
    mine: string
    busy: boolean
    done: (body: string, revision: number) => void
    cancel: () => void
}) {
    // The text of mine as it was when this opened: what someone chose must not move.
    const [text] = useState(mine)
    const versions = useQuery({
        queryKey: wikiKeys.merge(url, from, to),
        queryFn: async () => ({
            // Not there when the page was private to someone else at that time.
            base: await loadVersion(url, from).catch(() => undefined),
            theirs: await loadVersion(url, to),
        }),
        staleTime: Infinity,
    })
    if (versions.error) return <p role="alert">{versions.error.message}</p>
    if (!versions.data) return <LoadingRows label="Loading both texts" rows={3} />
    return (
        <MergeTexts
            key={to}
            base={versions.data.base?.body}
            mine={text}
            theirs={versions.data.theirs.body}
            name={versions.data.theirs.editor}
            busy={busy}
            cancel={cancel}
            done={(body) => done(body, to)}
        />
    )
}
