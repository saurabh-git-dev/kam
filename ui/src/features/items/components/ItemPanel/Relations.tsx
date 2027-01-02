import { CornerLeftUp } from "@kam/ui/icons"
import { itemsApi } from "../../../../shared/api/hooks/items"
import { useItemPanelLinks, useRelationSearch } from "../../hooks/useItemPanelLinks"
import { ParentPicker } from "../../ItemPickers"
import { usePanel } from "./context"
import { LinkedItem, LockedLink } from "./LinkedItem"
import { Property } from "./PropertyRow"
import { parentConflict } from "./relationKinds"

/** The parent, as a row of the properties: the parent to open, and the picker that changes it. */
export function ParentValue() {
    const { id, projectKey, canEdit, busy, write, at } = usePanel()
    const { planning, parent, restrictedParent } = useItemPanelLinks()
    const search = useRelationSearch(canEdit)
    const restricted = restrictedParent ? <LockedLink entry={restrictedParent} compact /> : null
    return (
        <Property icon={<CornerLeftUp />} name="Parent">
            <span id="relation-parent" tabIndex={-1} className="contents">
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
                                run: () => itemsApi.setItemParent({ ...at, body: { parentId } }),
                                wide: true,
                                conflict: parentConflict,
                            },
                            { onSuccess: done, onError: (e) => fail(e.message) },
                        )
                    }
                />
            </span>
        </Property>
    )
}
