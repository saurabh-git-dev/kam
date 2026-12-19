import { useQueryClient } from "@tanstack/react-query"
import { lazy, Suspense, useEffect } from "react"
import { useBoard } from "../../hooks/useBoardContext"

const loadPanel = () => import("../../../items/components/ItemPanel")
const ItemPanel = lazy(() => loadPanel().then((m) => ({ default: m.ItemPanel })))

/** Fetches the item panel early, so opening the first item does not wait for it. */
export function usePreloadPanel() {
    useEffect(() => void loadPanel().catch(() => {}), [])
}

/** The panel of the item the address names, with what the board knows about it. */
export function ItemPanelHost() {
    const { selected, data, view, workspace, projectKey, path, openItem, live, key } = useBoard()
    const client = useQueryClient()
    if (!selected) return null
    return (
        <Suspense>
            <ItemPanel
                references={view.references}
                restrictedRefs={view.restrictedByItem.get(selected) ?? []}
                workspace={workspace}
                fields={view.fields}
                fieldValues={data.fieldValues[selected] ?? {}}
                cycles={data.cycles}
                modules={data.modules}
                items={[...data.items, ...view.related]}
                people={data.people}
                canManage={data.canManage}
                canComment={data.canComment}
                openItem={openItem}
                states={data.states}
                key={selected}
                path={path}
                id={selected}
                labels={data.labels}
                projectKey={projectKey}
                canEdit={data.canEdit}
                close={() => openItem(null)}
                onSave={() => client.invalidateQueries({ queryKey: key })}
                unread={live.changes.filter((change) => change.itemId === selected)}
                markRead={live.markRead}
                onViewed={live.refresh}
            />
        </Suspense>
    )
}
