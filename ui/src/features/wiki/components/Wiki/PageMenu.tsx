import { DropdownMenuItem } from "@kam/ui"
import { confirm } from "../../../../shared/lib/confirm"
import { TextMenu } from "../../../../shared/editor/EditableText"
import type { WikiState } from "../../hooks/useWiki"
import type { WikiTree } from "../../hooks/useWikiTree"
import type { WikiWriting } from "../../hooks/useWikiWriting"

type Page = NonNullable<WikiState["page"]["data"]>

/** The menu of a page: copying it, Markdown, versions, moving it between shared and private, and deleting it. */
export function PageMenu({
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
    const { move, hide } = wiki
    const movable = canEdit && (current.private || wiki.byId.get(current.id)?.canHide)
    return (
        <TextMenu
            label="Page"
            text={current.body}
            editMarkdown={canEdit ? () => writing.edit(undefined, true) : undefined}
        >
            <DropdownMenuItem onClick={() => writing.setVersions(true)}>Versions</DropdownMenuItem>
            {movable && (
                <DropdownMenuItem
                    disabled={move.isPending}
                    onClick={() => tree.place(current.id, { private: !current.private })}
                >
                    {current.private ? "Move to shared" : "Move to Private"}
                </DropdownMenuItem>
            )}
            {canEdit && (
                <DropdownMenuItem
                    variant="destructive"
                    disabled={hide.isPending}
                    onClick={() =>
                        confirm(
                            {
                                title:
                                    "Delete “" +
                                    current.title +
                                    (current.private ? "”?" : "” for everyone?"),
                                about: "You can restore it under Deleted pages.",
                                action: "Delete",
                                danger: true,
                            },
                            () => hide.mutate({ page: current.id, action: "delete" }),
                        )
                    }
                >
                    Delete page
                </DropdownMenuItem>
            )}
        </TextMenu>
    )
}
