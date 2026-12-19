import { byVersion } from "../../../../shared/files/versions"
import { base, type WikiState } from "../../hooks/useWiki"
import { newPage, type WikiWriting } from "../../hooks/useWikiWriting"
import { WikiDraft } from "../Draft"
import { WikiTogether } from "../Together"

/** The open page or a new one in its editor: together with others, or alone as a draft in this browser. */
export function Writing({ wiki, writing }: { wiki: WikiState; writing: WikiWriting }) {
    const { id, page, files, index } = wiki
    const open = writing.writing!
    const current = page.data
    const filesEnabled = !!index.data?.filesEnabled
    // Text gets the newest version of a file.
    const latest = files.data && byVersion(files.data).map((group) => group.latest)
    const close = () => writing.setWriting(null)
    if (open.together && current)
        return (
            <WikiTogether
                key={current.id}
                url={base + "/" + current.id}
                page={current}
                at={open.at}
                upload={
                    filesEnabled
                        ? (file, replaces) => wiki.store(file, replaces, current.id)
                        : undefined
                }
                files={latest}
                close={close}
                published={wiki.refresh}
                alone={() => writing.setWriting({ ...open, together: false })}
            />
        )
    const name = open.start.id ?? newPage(open.start.private)
    return (
        <WikiDraft
            key={name}
            base={base}
            draftKey={writing.keyFor(name)}
            start={open.start}
            published={open.start.id ? current : undefined}
            at={open.at}
            markdown={open.markdown}
            upload={filesEnabled ? (file, replaces) => wiki.store(file, replaces) : undefined}
            files={open.start.id ? latest : undefined}
            close={close}
            done={async (saved) => {
                await wiki.refresh()
                if (id !== saved || !location.search) wiki.go(saved)
                close()
            }}
        />
    )
}
