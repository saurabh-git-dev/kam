import { Button, DialogBody, DialogFooter, DialogHeader, DialogTitle } from "@kam/ui"
import type { SaveRelationInput } from "@kam/api"
import { itemsApi } from "../../../../shared/api/hooks/items"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { Popup } from "../../../settings/SettingsParts"
import { useItemPanelLinks, type RelationSearch } from "../../hooks/useItemPanelLinks"
import { usePanel } from "./context"
import { relationConflict } from "./relationKinds"
import { addDialogSize } from "./styles"
import { RelationKinds, RelationTarget } from "./RelationTarget"

/** Adds a relation, or changes the kind of one, in a dialog over the panel. */
export function RelationDialog({ search }: { search: RelationSearch }) {
    const { relationEditor } = usePanel()
    const close = () => relationEditor.setEditing(null)
    return (
        <Popup value={relationEditor.editing} size={() => addDialogSize} onClose={close}>
            {() => <RelationForm search={search} close={close} />}
        </Popup>
    )
}

function RelationForm({ search, close }: { search: RelationSearch; close: () => void }) {
    const { write, at, relationEditor } = usePanel()
    const { relations } = useItemPanelLinks()
    const { kind, setKind, otherId, setOtherId } = relationEditor
    const editing = relations.find((relation) => relation.id === relationEditor.editing)
    const selected = search.choices.find((row) => row.id === otherId)
    return (
        <form
            aria-label={editing ? "Edit relation" : "Add relation"}
            className="contents"
            onSubmit={(event) => {
                event.preventDefault()
                const body = Object.fromEntries(
                    new FormData(event.currentTarget),
                ) as unknown as SaveRelationInput
                write.mutate(
                    editing
                        ? {
                              run: () =>
                                  itemsApi.updateRelation({ ...at, relation: editing.id, body }),
                              wide: true,
                              conflict: relationConflict,
                          }
                        : { run: () => itemsApi.addRelation({ ...at, body }), wide: true },
                    { onSuccess: close },
                )
            }}
        >
            <DialogHeader>
                <DialogTitle>{editing ? "Edit relation" : "Add relation"}</DialogTitle>
            </DialogHeader>
            <DialogBody className="gap-3">
                <input type="hidden" name="kind" value={kind} />
                <input type="hidden" name="otherId" value={otherId} />
                <RelationKinds kind={kind} choose={setKind} />
                <RelationTarget
                    rows={search.choices}
                    chosen={otherId}
                    choose={setOtherId}
                    onSearch={search.setSearch}
                />
                <ErrorText error={write.error} />
            </DialogBody>
            <DialogFooter>
                <Button type="button" variant="secondary" onClick={close}>
                    Cancel
                </Button>
                <Button type="submit" disabled={write.isPending || !selected}>
                    {editing ? "Save relation" : "Add relation"}
                </Button>
            </DialogFooter>
        </form>
    )
}
