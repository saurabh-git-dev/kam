import { Sheet, SheetContent, SheetTitle } from "@kam/ui"
import { body, mainColumn, sheet, sideColumn } from "./styles"
import { useQuery, useQueryClient } from "@tanstack/react-query"
import { useRef, useState } from "react"
import { itemDetailsOptions } from "../../../../shared/api/hooks/items"
import { detailOf } from "../../itemAnswer"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { SaveError } from "../../../../shared/lively/SaveError"
import { CommentDialog } from "../../CommentDialog"
import { useCommentOutbox } from "../../hooks/useCommentOutbox"
import { draftKey, useItemPanelComments } from "../../hooks/useItemPanelComments"
import { useItemPanelHistory } from "../../hooks/useItemPanelHistory"
import { useItemPanelLayout, useItemPanelShortcuts } from "../../hooks/useItemPanelLayout"
import { useItemPanelReads } from "../../hooks/useItemPanelReads"
import { useRelationEditor } from "../../hooks/useItemPanelLinks"
import { useItemPanelScroll } from "../../hooks/useItemPanelScroll"
import { useItemPanelWrite } from "../../hooks/useItemPanelWrite"
import { useNarrowPanel } from "../../hooks/useNarrowPanel"
import { Byline, mergedBody } from "./Byline"
import { Composer } from "./Comments"
import { ItemPanelContext, type Entry, type ItemPanelProps, type ItemPanelValue } from "./context"
import { Feed } from "./Feed"
import { Header } from "./Header"
import { ItemLoading } from "./Loading"
import { Notices } from "./Notices"
import { PhoneSide } from "./PhoneSide"
import { ReadOnlyNote } from "./ReadOnlyNote"
import { Side } from "./Side"

export type { ItemPanelProps } from "./context"

const byline = (one: Entry) => <Byline entry={one} />

export function ItemPanel(props: ItemPanelProps) {
    const { workspace, path, id, projectKey, canEdit, close, onSave, people, items } = props
    const { unread = [], unreadPending = false, quiet, markRead, readError } = props
    const layout = useItemPanelLayout()
    const { tab, filter, setFilter } = layout
    const reading = tab === "Description"
    const phone = useNarrowPanel()
    const feed = useRef<HTMLDivElement>(null)
    const dialog = useRef<HTMLDivElement>(null)
    const client = useQueryClient()
    const url = path + "/items/" + id
    // Comments that were typed but not sent open again where they were.
    const drafts = draftKey(client.getQueryData<{ email: string }>(["me"])?.email ?? "", url)
    const myId = client.getQueryData<{ id: string }>(["me"])?.id
    const readOnlyRole = !canEdit ? people.find((one) => one.id === myId)?.readOnly : ""
    const commenting = useItemPanelComments(drafts)
    const [commentsAdded, setCommentsAdded] = useState(0)
    const itemLink = new URL(location.pathname, location.origin)
    const linkItem = items.find((row) => row.id === id)
    itemLink.searchParams.set("item", linkItem ? projectKey + "-" + linkItem.number : id)
    itemLink.searchParams.set("tab", tab.toLowerCase())
    const at = { key: projectKey, item: id }
    const detail = useQuery(itemDetailsOptions(url))
    const history = useItemPanelHistory(url, filter)
    const shown = detail.data && detailOf(detail.data, history.files)
    const item = shown
    const reads = useItemPanelReads({
        opened: detail.isSuccess,
        at,
        workspace,
        filter,
        unread,
        quiet,
        markRead,
        feed,
    })
    const { write, refresh } = useItemPanelWrite(url, workspace, onSave)
    const outbox = useCommentOutbox(url, onSave)
    useItemPanelShortcuts({ dialog, canEdit })
    const relationEditor = useRelationEditor(shown?.relations ?? [])
    const scroll = useItemPanelScroll({
        feed,
        filter,
        setFilter,
        comments: history.commentIds,
        others: history.comments.filter((one) => one.actorId !== myId).map((one) => one.id),
        reading: history.reading,
        // The description tab holds no feed to scroll; coming back opens the feed as it opens at first.
        ready: !!item && !reading,
        added: commentsAdded,
        firstUnread: reads.firstUnread,
        unreadPending,
    })
    const panel: ItemPanelValue = {
        ...props,
        unread,
        url,
        itemLink: itemLink.href,
        at,
        detail: shown,
        write,
        busy: write.isPending || !canEdit,
        refresh,
        ...layout,
        relationEditor,
        drafts,
        history,
        commenting,
        outbox,
        unreadComments: reads.unreadComments,
        linked: scroll.linked,
        newFrom: scroll.newFrom,
    }
    return (
        <ItemPanelContext value={panel}>
            <Sheet
                open
                onOpenChange={(next, { reason }) => {
                    // Escape puts a notice away first, and closes the item the next time.
                    if (reason === "escape-key" && reads.notices.length) reads.dismiss()
                    else if (!next) close()
                }}
            >
                <SheetContent
                    ref={dialog}
                    showCloseButton={false}
                    data-item-sheet
                    // The panel takes focus itself, so no button shows a focus ring before a key is pressed.
                    initialFocus="[data-item-sheet]"
                    className={sheet}
                >
                    <SheetTitle className="sr-only">{item?.title ?? "Work item"}</SheetTitle>
                    <Header />
                    {detail.isPending && <ItemLoading />}
                    <ErrorText error={detail.error} />
                    <SaveError error={write.error} />
                    <ErrorText error={reads.error ?? readError} />

                    {item && (
                        <>
                            <ReadOnlyNote readOnly={readOnlyRole} />
                            <div className={body}>
                                <div className={mainColumn}>
                                    <Feed feed={feed} after={phone && <PhoneSide />} />
                                    {!reading && (
                                        <Notices
                                            notices={reads.notices}
                                            arrived={scroll.arrived}
                                            showArrived={scroll.showArrived}
                                            firstUnread={reads.firstUnread}
                                            dismiss={reads.dismiss}
                                            read={reads.readNotices}
                                        />
                                    )}
                                    {props.canComment && !reading && (
                                        <Composer
                                            key={commentsAdded}
                                            added={() => setCommentsAdded((count) => count + 1)}
                                        />
                                    )}
                                </div>
                                {!phone && (
                                    <aside
                                        className={sideColumn}
                                        aria-label="Details"
                                        data-item-side
                                    >
                                        <Side />
                                    </aside>
                                )}
                            </div>
                        </>
                    )}
                    <CommentDialog
                        comments={history.inOrder}
                        open={commenting.reading}
                        show={commenting.setReading}
                        about={byline}
                        files={shown?.attachments ?? []}
                        base={url + "/attachments/"}
                        pilot={(one) => history.answers.has(one)}
                        body={(one) => mergedBody(one, history.mergeRefs)}
                    />
                </SheetContent>
            </Sheet>
        </ItemPanelContext>
    )
}
