import { Button, DialogBody, DialogFooter, DialogHeader, DialogTitle } from "@kam/ui"
import type { SaveRelationInput } from "@kam/api"
import { Layers } from "@kam/ui/icons"
import { WorkflowIcon } from "@kam/ui/workflow"
import { itemsApi } from "../../../../shared/api/hooks/items"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { Popup } from "../../../settings/SettingsParts"
import { referenceState } from "../../boardDisplay"
import { useItemPanelLinks, type RelationSearch } from "../../hooks/useItemPanelLinks"
import { ItemPicker } from "../../ItemPickers"
import { RelationIcon } from "../../RelationIcon"
import { usePanel } from "./context"
import { TargetDisplay } from "./LinkedItem"
import { relationConflict, relationNames, type RelationKind } from "./relationKinds"

const field = "grid gap-1.5 text-sm"

/** Adds a relation, or changes the kind of one, in a dialog over the panel. */
export function RelationDialog({ search }: { search: RelationSearch }) {
    const { relationEditor } = usePanel()
    const close = () => relationEditor.setEditing(null)
    return (
        <Popup value={relationEditor.editing} wide onClose={close}>
            {() => <RelationForm search={search} close={close} />}
        </Popup>
    )
}

function RelationForm({ search, close }: { search: RelationSearch; close: () => void }) {
    const { projectKey, states, write, at, relationEditor } = usePanel()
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
                <div className={field}>
                    <ItemPicker
                        fieldId="relation-kind"
                        name="relationship"
                        title="Relationship"
                        busy={write.isPending}
                        disabled={write.isPending}
                        options={Object.entries(relationNames).map(([value, label]) => ({
                            id: value,
                            text: label,
                            selected: value === kind,
                            icon: <RelationIcon label={label} size={15} />,
                        }))}
                        onChoose={(value) => setKind(value as RelationKind)}
                    >
                        <RelationIcon label={relationNames[kind]} size={15} />
                        {relationNames[kind]}
                    </ItemPicker>
                </div>
                <div className={field}>
                    <ItemPicker
                        fieldId="relation-target"
                        name="relation-target"
                        title="Related item"
                        search
                        onSearch={search.setSearch}
                        busy={write.isPending}
                        disabled={write.isPending}
                        options={search.choices.map((row) => ({
                            id: row.id,
                            text: row.title,
                            keywords: (row.projectKey ?? projectKey) + "-" + row.number,
                            selected: row.id === otherId,
                            icon: (
                                <>
                                    <WorkflowIcon {...referenceState(row, states)} />
                                    <span className="text-xs text-ink-faint">
                                        {(row.projectKey ?? projectKey) + "-" + row.number}
                                    </span>
                                </>
                            ),
                        }))}
                        onChoose={setOtherId}
                    >
                        {selected ? (
                            <TargetDisplay row={selected} />
                        ) : (
                            <>
                                <Layers size={15} className="text-ink-faint" />
                                Select an item
                            </>
                        )}
                    </ItemPicker>
                </div>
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
