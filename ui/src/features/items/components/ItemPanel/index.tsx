import { Sheet, SheetContent, SheetTitle } from "@kam/ui"
import { body, overview, rail, sheet } from "./styles"
import { useQuery, useQueryClient } from "@tanstack/react-query"
import { useRef, useState } from "react"
import { itemDetailsOptions } from "../../../../shared/api/hooks/items"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { CommentDialog } from "../../CommentDialog"
import { DevelopmentLinks } from "../../DevelopmentLinks"
import { draftKey, useItemPanelComments } from "../../hooks/useItemPanelComments"
import { useItemPanelHistory } from "../../hooks/useItemPanelHistory"
import { useItemPanelLayout, useItemPanelShortcuts } from "../../hooks/useItemPanelLayout"
import { useItemPanelReads } from "../../hooks/useItemPanelReads"
import { useRelationEditor } from "../../hooks/useItemPanelRelations"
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
import { Notices, ReadOnlyNote } from "./Notices"
import { Overview } from "./Overview"
import { Relations } from "./Relations"
import { Resources } from "./Resources"
import { ItemTabPanel, TabList, tabId } from "./Tabs"

export type { ItemPanelProps } from "./context"

const byline = (one: Entry) => <Byline entry={one} />

/** An open work item beside the board, or split into its overview and its tabs on a wide screen. */
export function ItemPanel(props: ItemPanelProps) {
    const { workspace, path, id, projectKey, canEdit, close, onSave, people, items } = props
    const { unread = [], markRead, onViewed } = props
    const layout = useItemPanelLayout()
    const { split, current, setTab, compact } = layout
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
    const at = { key: projectKey, item: id }
    const detail = useQuery(itemDetailsOptions(url))
    const item = detail.data?.item
    const reads = useItemPanelReads({
        opened: detail.isSuccess,
        at,
        workspace,
        unread,
        markRead,
        onViewed,
        feed,
    })
    const { write, refresh } = useItemPanelWrite(url, workspace, onSave)
    const focusProperty = useItemPanelShortcuts({ dialog, canEdit, split, setTab })
    const relationEditor = useRelationEditor(detail.data?.relations ?? [], setTab)
    const history = useItemPanelHistory(detail.data, url, current)
    const { linked, linkGone } = useItemPanelScroll({
        feed,
        current,
        setTab,
        comments: history.comments,
        ready: !!item,
        split,
        added: commentsAdded,
        unreadComments: reads.unreadComments,
    })
    const panel: ItemPanelValue = {
        ...props,
        unread,
        url,
        itemLink: itemLink.href,
        at,
        detail: detail.data,
        write,
        busy: write.isPending || !canEdit,
        refresh,
        current,
        setTab,
        relationEditor,
        drafts,
        history,
        commenting,
        unreadComments: reads.unreadComments,
        readComments: reads.readComments,
        linked,
    }
    return (
        <ItemPanelContext value={panel}>
            <Sheet
                open
                onOpenChange={(next) => {
                    if (!next) close()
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

                    {item && (
                        <>
                            <Notices notices={reads.notices} dismiss={() => reads.setNotices([])} />
                            <ReadOnlyNote readOnly={readOnlyRole} />
                            <div className={body(split)}>
                                <div
                                    className={overview(split)}
                                    role={split ? "region" : "tabpanel"}
                                    aria-label="Overview"
                                    id={"panel-" + tabId("Overview")}
                                    hidden={!split && current !== "Overview"}
                                >
                                    <Overview compact={compact} />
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
                                        name="Attachments"
                                        selected={current === "Attachments"}
                                    >
                                        <Resources />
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
                                    {(current === "Comments" || current === "Activity") && (
                                        <Feed key={current} feed={feed} linkGone={linkGone} />
                                    )}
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
                        files={detail.data?.attachments ?? []}
                        base={url + "/attachments/"}
                        pilot={(one) => history.answers.has(one)}
                        body={(one) => mergedBody(one, history.mergeRefs)}
                    />
                </SheetContent>
            </Sheet>
        </ItemPanelContext>
    )
}
