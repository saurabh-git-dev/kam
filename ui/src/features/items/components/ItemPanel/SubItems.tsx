import { Button } from "@kam/ui"
import { X } from "@kam/ui/icons"
import { itemsApi } from "../../../../shared/api/hooks/items"
import { useItemPanelLinks, type RelationSearch } from "../../hooks/useItemPanelRelations"
import { SubItemActions } from "../../ItemPickers"
import { RelationIcon } from "../../RelationIcon"
import { usePanel, type Write } from "./context"
import { LinkedItem, LockedLink } from "./LinkedItem"
import { parentConflict } from "./relationKinds"

/** The sub-items, how many of them are done, and adding, linking or unlinking one. */
export function SubItems({ search }: { search: RelationSearch }) {
    const { id, projectKey, canEdit, busy, write, at, detail } = usePanel()
    const { children, completedChildren, restrictedChildren } = useItemPanelLinks()
    if (!children.length && !restrictedChildren.length && !canEdit) return null
    return (
        <section
            aria-label="Hierarchy"
            className="grid gap-2 border-t border-(--border) py-3 max-md:grid-cols-[minmax(0,1fr)]"
        >
            <div className="flex flex-wrap items-center justify-between gap-2">
                <h4 className="flex items-center gap-2 text-sm font-medium">
                    <RelationIcon label="Sub-item" size={15} />
                    Sub-items
                    {children.length > 0 && (
                        <span className="text-xs text-muted" title="Completed visible sub-items">
                            {completedChildren} / {children.length}
                        </span>
                    )}
                </h4>
                {canEdit && (
                    <SubItemActions
                        id={id}
                        items={search.rows}
                        projectKey={projectKey}
                        busy={busy}
                        onSearch={search.setSearch}
                        save={(action, done, fail) => {
                            const request: Write =
                                "childId" in action
                                    ? {
                                          run: () =>
                                              itemsApi.setItemParent({
                                                  ...search.childAt(action.childId),
                                                  body: { parentId: id },
                                              }),
                                          wide: true,
                                          conflict: parentConflict,
                                      }
                                    : {
                                          run: () =>
                                              itemsApi.addChildItem({
                                                  ...at,
                                                  body: {
                                                      title: action.title,
                                                      stateId: detail?.item.stateId ?? "",
                                                  },
                                              }),
                                          wide: true,
                                      }
                            write.mutate(request, {
                                onSuccess: done,
                                onError: (e) => fail(e.message),
                            })
                        }}
                    />
                )}
            </div>
            {restrictedChildren.map((r) => (
                <div key={r.displayKey} className="flex items-center gap-2">
                    <RelationIcon label="Sub-item" />
                    <LockedLink entry={r} />
                </div>
            ))}
            {children.length > 0 && (
                <ul>
                    {children.map((child) => (
                        <li
                            key={child.id}
                            id={"child-" + child.id}
                            tabIndex={-1}
                            className="flex items-center gap-1"
                        >
                            <LinkedItem row={child} label="Sub-item" />
                            {canEdit && child.writable !== false && (
                                <Button
                                    variant="ghost"
                                    size="icon-sm"
                                    className="text-muted hover:text-red-500"
                                    aria-label={
                                        "Unlink sub-item " +
                                        (child.projectKey ?? projectKey) +
                                        "-" +
                                        child.number
                                    }
                                    title="Unlink sub-item"
                                    disabled={busy}
                                    onClick={() =>
                                        write.mutate({
                                            run: () =>
                                                itemsApi.setItemParent({
                                                    ...search.childAt(child.id),
                                                    body: { parentId: "" },
                                                }),
                                            wide: true,
                                            conflict: parentConflict,
                                        })
                                    }
                                >
                                    <X size={14} />
                                </Button>
                            )}
                        </li>
                    ))}
                </ul>
            )}
        </section>
    )
}
