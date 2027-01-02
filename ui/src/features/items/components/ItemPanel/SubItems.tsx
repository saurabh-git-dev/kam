import { Button, Progress } from "@kam/ui"
import { X } from "@kam/ui/icons"
import { itemsApi } from "../../../../shared/api/hooks/items"
import { Faces } from "../../../../shared/components/People"
import { useItemPanelLinks, useRelationSearch } from "../../hooks/useItemPanelLinks"
import { SubItemActions } from "../../ItemPickers"
import { RelationIcon } from "../../RelationIcon"
import { usePanel, type Write } from "./context"
import { LinkedItem, LockedLink } from "./LinkedItem"
import { parentConflict } from "./relationKinds"

/** How far the sub-items are, one row each with its status, key, title and people, then adding one. */
export function SubItems() {
    const { id, projectKey, canEdit, busy, write, at, detail, people } = usePanel()
    const search = useRelationSearch(canEdit)
    const { children, completedChildren, restrictedChildren } = useItemPanelLinks()
    const unlink = (childId: string) =>
        write.mutate({
            run: () =>
                itemsApi.setItemParent({ ...search.childAt(childId), body: { parentId: "" } }),
            wide: true,
            conflict: parentConflict,
        })
    return (
        <div aria-label="Hierarchy" role="group">
            {children.length > 0 && (
                <Progress
                    value={(completedChildren / children.length) * 100}
                    aria-label={completedChildren + " of " + children.length + " sub-items done"}
                    className="mx-2 mt-1 mb-2"
                />
            )}
            <ul>
                {restrictedChildren.map((r) => (
                    <li key={r.displayKey} className="flex items-center gap-2 px-2">
                        <RelationIcon label="Sub-item" />
                        <LockedLink entry={r} />
                    </li>
                ))}
                {children.map((child) => {
                    const ids = "assigneeIds" in child ? child.assigneeIds : []
                    const assigned = people.filter((one) => ids.includes(one.id))
                    const key = (child.projectKey ?? projectKey) + "-" + child.number
                    return (
                        <li
                            key={child.id}
                            id={"child-" + child.id}
                            tabIndex={-1}
                            className="group/row flex items-center gap-1"
                        >
                            <LinkedItem row={child} label="Sub-item" />
                            <Faces people={assigned} />
                            {canEdit && child.writable !== false && (
                                <Button
                                    variant="ghost"
                                    size="icon-xs"
                                    className="opacity-0 group-hover/row:opacity-100 focus-visible:opacity-100 pointer-coarse:opacity-100"
                                    aria-label={"Unlink sub-item " + key}
                                    title="Unlink sub-item"
                                    disabled={busy}
                                    onClick={() => unlink(child.id)}
                                >
                                    <X />
                                </Button>
                            )}
                        </li>
                    )
                })}
            </ul>
            {!children.length && !restrictedChildren.length && !canEdit && (
                <p className="px-2 text-sm text-ink-faint">No sub-items</p>
            )}
            {canEdit && (
                <div className="mt-1">
                    <SubItemActions
                        id={id}
                        items={search.rows}
                        projectKey={projectKey}
                        busy={busy}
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
                                                      stateId: detail?.stateId ?? "",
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
                </div>
            )}
        </div>
    )
}
