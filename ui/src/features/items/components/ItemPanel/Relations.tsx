import { itemsApi } from "../../../../shared/api/hooks/items"
import { useItemPanelLinks, useRelationSearch } from "../../hooks/useItemPanelRelations"
import { ParentPicker } from "../../ItemPickers"
import { usePanel } from "./context"
import { LinkedItem, LockedLink } from "./LinkedItem"
import { RelatedItems } from "./RelatedItems"
import { parentConflict } from "./relationKinds"
import { SubItems } from "./SubItems"

export function Relations({ selected }: { selected: boolean }) {
    const { id, projectKey, canEdit, busy, write, at } = usePanel()
    const { planning, parent, restrictedParent } = useItemPanelLinks()
    const search = useRelationSearch(selected && canEdit)
    const restricted = restrictedParent ? <LockedLink entry={restrictedParent} /> : null
    return (
        <>
            {(parent || restricted || canEdit) && (
                <section
                    id="relation-parent"
                    tabIndex={-1}
                    aria-label="Parent"
                    className="mb-3 flex flex-wrap items-center justify-between gap-2"
                >
                    <ParentPicker
                        id={id}
                        items={search.rows}
                        projectKey={projectKey}
                        canEdit={
                            canEdit &&
                            !!planning &&
                            !planning.parentRestricted &&
                            parent?.writable !== false
                        }
                        busy={busy}
                        parentLink={
                            parent ? <LinkedItem row={parent} label="Parent" compact /> : restricted
                        }
                        save={(parentId, done, fail) =>
                            write.mutate(
                                {
                                    run: () =>
                                        itemsApi.setItemParent({ ...at, body: { parentId } }),
                                    wide: true,
                                    conflict: parentConflict,
                                },
                                { onSuccess: done, onError: (e) => fail(e.message) },
                            )
                        }
                    />
                </section>
            )}
            <SubItems search={search} />
            <RelatedItems search={search} />
        </>
    )
}
