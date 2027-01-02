import { Button } from "@kam/ui"
import type { SaveRelationInput } from "@kam/api"
import { Layers } from "@kam/ui/icons"
import { WorkflowIcon } from "@kam/ui/workflow"
import { itemsApi } from "../../../../shared/api/hooks/items"
import { referenceState } from "../../boardDisplay"
import { useItemPanelLinks, type RelationSearch } from "../../hooks/useItemPanelLinks"
import { ItemPicker } from "../../ItemPickers"
import { RelationIcon } from "../../RelationIcon"
import { usePanel } from "./context"
import { TargetDisplay } from "./LinkedItem"
import { relationConflict, relationNames, type RelationKind } from "./relationKinds"

export function RelationForm({ search }: { search: RelationSearch }) {
    const { projectKey, states, write, at, relationEditor } = usePanel()
    const { relations } = useItemPanelLinks()
    const { kind, setKind, otherId, setOtherId } = relationEditor
    const editing = relations.find((relation) => relation.id === relationEditor.editing)
    const selected = search.choices.find((row) => row.id === otherId)
    return (
        <form
            className="mt-2 grid gap-2"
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
                    { onSuccess: () => relationEditor.setEditing(null) },
                )
            }}
        >
            <input type="hidden" name="kind" value={kind} />
            <input type="hidden" name="otherId" value={otherId} />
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
            <div className="flex gap-2">
                <Button
                    type="submit"
                    variant="outline"
                    size="sm"
                    disabled={write.isPending || !selected}
                >
                    {editing ? "Save relationship" : "Add relationship"}
                </Button>
                <button type="button" onClick={() => relationEditor.setEditing(null)}>
                    Cancel
                </button>
            </div>
        </form>
    )
}
