import { Button } from "@kam/ui"
import { Pencil } from "@kam/ui/icons"
import { confirm } from "../../../../shared/lib/confirm"
import { Markdown } from "../../../../shared/editor/Markdown"
import { dateText, fullText } from "../../../../shared/lib/dates"
import { base, type WikiState } from "../../hooks/useWiki"
import type { WikiTree } from "../../hooks/useWikiTree"
import type { WikiWriting } from "../../hooks/useWikiWriting"
import { content, draftBar, title } from "../../styles"
import { WikiBlocks } from "../../WikiBlocks"
import { WikiVersions } from "../../WikiVersions"
import { PageMenu } from "./PageMenu"

type Page = NonNullable<WikiState["page"]["data"]>

/** A page to read: a draft waiting for it, who writes now, its title and menu, who edited it last, and its text. */
export function PageView({
    current,
    wiki,
    tree,
    writing,
}: {
    current: Page
    wiki: WikiState
    tree: WikiTree
    writing: WikiWriting
}) {
    const canEdit = !!wiki.index.data?.canEdit
    const { hide } = wiki
    return (
        <>
            {writing.kept && (
                <div className={draftBar}>
                    <small>You have a draft of this page that is not published.</small>
                    <Button
                        variant="outline"
                        size="sm"
                        onClick={() =>
                            confirm(
                                { title: "Discard this draft?", action: "Discard", danger: true },
                                writing.discard,
                            )
                        }
                    >
                        Discard
                    </Button>
                    <Button size="sm" onClick={() => writing.edit()}>
                        Continue
                    </Button>
                </div>
            )}
            {!writing.kept && canEdit && current.draft && (
                <div className={draftBar}>
                    <small>There is a draft of this page that is not published.</small>
                    <Button size="sm" onClick={() => writing.edit()}>
                        Open the draft
                    </Button>
                </div>
            )}
            {current.writers.length > 0 && (
                <p role="status" className="mb-3 flex items-center gap-2 text-xs text-muted">
                    <span className="size-2 rounded-full bg-green-500" aria-hidden />
                    {current.writers.join(", ")} {current.writers.length === 1 ? "is" : "are"}{" "}
                    writing on this page now
                </p>
            )}
            <div className="mb-2 flex items-start gap-2">
                <h2 className={title}>{current.title}</h2>
                {canEdit && (
                    <Button
                        variant="ghost"
                        size="icon-sm"
                        className="mr-auto"
                        aria-label="Edit page"
                        title="Edit page"
                        onClick={() => writing.edit({ block: 0, left: 0, down: 0 })}
                    >
                        <Pencil size={15} />
                    </Button>
                )}
                <PageMenu current={current} wiki={wiki} tree={tree} writing={writing} />
            </div>
            {hide.error &&
                hide.variables.action === "delete" &&
                hide.variables.page === current.id && (
                    <p role="alert" className="mb-2">
                        {hide.error.message}
                    </p>
                )}
            <p className="mb-8 text-xs text-muted">
                Edited by {current.editor} ·{" "}
                <time dateTime={current.updatedAt} title={fullText(current.updatedAt)}>
                    {dateText(current.updatedAt)}
                </time>
                {current.revision > 1 && (
                    <>
                        {" · "}
                        <button
                            type="button"
                            className="hover:text-foreground hover:underline"
                            onClick={() => writing.setVersions(true)}
                        >
                            Versions
                        </button>
                    </>
                )}
            </p>
            {writing.versions && (
                <WikiVersions
                    url={base + "/" + current.id}
                    page={current}
                    canEdit={canEdit}
                    close={() => writing.setVersions(false)}
                    restored={async () => {
                        await wiki.refresh()
                        writing.setVersions(false)
                    }}
                />
            )}
            <div className={content}>
                {current.body ? (
                    <WikiBlocks page={current.id} text={current.body}>
                        <Markdown text={current.body} />
                    </WikiBlocks>
                ) : (
                    <p className="text-muted">This page is empty.</p>
                )}
            </div>
        </>
    )
}
