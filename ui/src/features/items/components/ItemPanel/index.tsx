import { Sheet, SheetContent, SheetTitle } from "@kam/ui"
import { body, overview, rail, sheet } from "./styles"
import { useQuery, useQueryClient } from "@tanstack/react-query"
import { useRef, useState } from "react"
import { itemDetailsOptions } from "../../../../shared/api/hooks/items"
import { detailOf } from "../../itemAnswer"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { CommentDialog } from "../../CommentDialog"
import { DevelopmentLinks } from "../../DevelopmentLinks"
import { useCommentOutbox } from "../../hooks/useCommentOutbox"
import { draftKey, useItemPanelComments } from "../../hooks/useItemPanelComments"
import { useItemPanelHistory } from "../../hooks/useItemPanelHistory"
import { tabName } from "../../itemTabs"
import { useItemPanelLayout, useItemPanelShortcuts } from "../../hooks/useItemPanelLayout"
import { useItemPanelReads } from "../../hooks/useItemPanelReads"
import { useRelationEditor } from "../../hooks/useItemPanelLinks"
import { useItemPanelScroll } from "../../hooks/useItemPanelScroll"
import { useItemPanelWrite } from "../../hooks/useItemPanelWrite"
// The styles of the development links and the key button, which show in the panel and leave with it.
import { SlackThreads } from "../../SlackThreads"
import { Byline, mergedBody } from "./Byline"
import { Composer } from "./Comments"
import { ItemPanelContext, type Entry, type ItemPanelProps, type ItemPanelValue } from "./context"
import { Feed } from "./Feed"
import { Header } from "./Header"
import { ItemLoading } from "./Loading"
import { Notices } from "./Notices"
import { Overview } from "./Overview"
import { ReadOnlyNote } from "./ReadOnlyNote"
import { Relations } from "./Relations"
import { Subscriptions } from "./Subscriptions"
import { SplitHandle, useSplit } from "./SplitHandle"
import { ItemTabPanel, TabList, tabId } from "./Tabs"

export type { ItemPanelProps } from "./context"

const byline = (one: Entry) => <Byline entry={one} />

export function ItemPanel(props: ItemPanelProps) {
    const { workspace, path, id, projectKey, canEdit, close, onSave, people, items } = props
    const { unread = [], unreadPending = false, quiet, markRead, readError } = props
    const layout = useItemPanelLayout()
    const { split, current, setTab } = layout
    const columns = useSplit()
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
    itemLink.searchParams.set("tab", tabName(current))
    const at = { key: projectKey, item: id }
    const detail = useQuery(itemDetailsOptions(url))
    const history = useItemPanelHistory(url, current)
    const shown = detail.data && detailOf(detail.data, history.files)
    const item = shown
    const reads = useItemPanelReads({
        opened: detail.isSuccess,
        at,
        workspace,
        current,
        unread,
        quiet,
        markRead,
        feed,
    })
    const { write, refresh } = useItemPanelWrite(url, workspace, onSave)
    const outbox = useCommentOutbox(url, onSave)
    const focusProperty = useItemPanelShortcuts({ dialog, canEdit, split, setTab })
    const relationEditor = useRelationEditor(shown?.relations ?? [], setTab)
    const scroll = useItemPanelScroll({
        feed,
        current,
        setTab,
        comments: history.commentIds,
        others: history.comments.filter((one) => one.actorId !== myId).map((one) => one.id),
        reading: history.reading,
        ready: !!item,
        split,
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
        current,
        setTab,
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
                    onKeyDown={focusProperty}
                    showCloseButton={false}
                    data-item-sheet
                    className={sheet(split)}
                >
                    <SheetTitle className="sr-only">{item?.title ?? "Work item"}</SheetTitle>
                    <Header layout={layout} />
                    {detail.isPending && <ItemLoading split={split} />}
                    <ErrorText error={detail.error} />
                    <ErrorText error={write.error} />
                    <ErrorText error={reads.error ?? readError} />

                    {item && (
                        <>
                            <ReadOnlyNote readOnly={readOnlyRole} />
                            <div
                                className={body(split)}
                                style={split ? columns.columns : undefined}
                            >
                                {split && <SplitHandle share={columns.share} save={columns.save} />}
                                <div
                                    className={overview(split)}
                                    role={split ? "region" : "tabpanel"}
                                    aria-label="Overview"
                                    id={"panel-" + tabId("Overview")}
                                    hidden={!split && current !== "Overview"}
                                >
                                    <Overview />
                                </div>
                                <div className={rail(split)}>
                                    <TabList split={split} />
                                    <ItemTabPanel
                                        name="Relations"
                                        selected={current === "Relations"}
                                    >
                                        <Relations selected={current === "Relations"} />
                                    </ItemTabPanel>
                                    <ItemTabPanel
                                        name="Development and Slack"
                                        selected={current === "Development and Slack"}
                                    >
                                        <DevelopmentLinks
                                            onChange={onSave}
                                            itemURL={url}
                                            itemKey={projectKey + "-" + item.number}
                                            canEdit={canEdit}
                                        />
                                        <SlackThreads itemURL={url} canEdit={canEdit} />
                                    </ItemTabPanel>
                                    <ItemTabPanel
                                        name="Subscriptions"
                                        selected={current === "Subscriptions"}
                                    >
                                        <Subscriptions />
                                    </ItemTabPanel>
                                    {(current === "Comments" || current === "Activities") && (
                                        <Feed key={current} feed={feed} />
                                    )}
                                    <Notices
                                        split={split}
                                        notices={reads.notices}
                                        arrived={scroll.arrived}
                                        showArrived={scroll.showArrived}
                                        firstUnread={reads.firstUnread}
                                        dismiss={reads.dismiss}
                                        read={reads.readNotices}
                                    />
                                    {props.canComment && (
                                        <Composer
                                            key={commentsAdded}
                                            hidden={current !== "Comments"}
                                            added={() => setCommentsAdded((count) => count + 1)}
                                        />
                                    )}
                                </div>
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
