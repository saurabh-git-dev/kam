import { CornerLeftUp } from "@kam/ui/icons"
import { itemsApi } from "../../../../shared/api/hooks/items"
import { useItemPanelLinks, useRelationSearch } from "../../hooks/useItemPanelLinks"
import { referenceState } from "../../boardDisplay"
import { ParentDialog } from "../../ItemPickers"
import { usePanel } from "./context"
import { LinkedItem, LockedLink } from "./LinkedItem"
import { Property } from "./PropertyRow"
import { parentConflict } from "./relationKinds"

/** The parent, as a row of the properties: the parent to open, and the dialog that changes it. */
export function ParentValue() {
    const { id, projectKey, canEdit, busy, write, at, states } = usePanel()
    const { planning, parent, restrictedParent } = useItemPanelLinks()
    const search = useRelationSearch(canEdit)
    const restricted = restrictedParent ? <LockedLink entry={restrictedParent} compact /> : null
    return (
        <Property icon={<CornerLeftUp />} name="Parent">
            <span id="relation-parent" tabIndex={-1} className="contents">
                <ParentDialog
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
                    onSearch={search.setSearch}
                    stateOf={(row) => referenceState(row, states)}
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
