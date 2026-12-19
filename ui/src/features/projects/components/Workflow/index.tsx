import { Button, Skeleton } from "@kam/ui"
import { Plus } from "@kam/ui/icons"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { BlockedSettings } from "../../../items/BlockedWork"
import { More, PageOrCard } from "../../../settings/SettingsParts"
import { useWorkflowSettings } from "../../hooks/useWorkflowSettings"
import { EntryForm } from "./EntryForm"
import { EntryList } from "./EntryList"
import { FieldSettings } from "./FieldSettings"
import { RemoveEntry } from "./RemoveEntry"
import { defaultLabels, words, type Kind } from "./words"
import { productName } from "../../../../shared/lib/product"

const kinds = { statuses: "states", labels: "labels" } as const

type WorkflowPart = "statuses" | "labels" | "blocked" | "fields"

/** One part of a project's workflow as a page: its statuses, labels, fields, or what blocked work may do. */
export function WorkflowSettings({
    workspace,
    projectKey,
    part,
}: {
    workspace: string
    projectKey: string
    part: WorkflowPart
}) {
    const workflow = useWorkflowSettings(workspace, projectKey)
    const { board, write, editing, removing, start } = workflow
    if (board.error) return <ErrorText error={board.error} />
    if (!board.data) return <Skeleton className="h-72 w-full" aria-label="Loading settings" />
    const { usage, states, labels, canManage } = board.data
    const rows = { states, labels }
    const used = (kind: Kind, id: string) => usage?.[kind]?.[id] ?? 0
    const shared = { projectKey, boardKey: workflow.key, canManage, page: true }
    const kind: Kind | undefined = kinds[part as keyof typeof kinds]
    const missing = defaultLabels.some((name) => !labels.some((label) => label.defaultKey === name))
    return (
        <div className="grid gap-6">
            {!canManage && <p className="text-muted">Only project admins can change these.</p>}
            {!editing && !removing && <ErrorText error={write.error} />}
            {kind && (
                <PageOrCard
                    page
                    title={words[kind].title}
                    about={words[kind].about}
                    action={
                        canManage && (
                            <Button
                                size="sm"
                                onClick={() => start(() => workflow.setEditing({ kind }))}
                            >
                                <Plus /> New {words[kind].one}
                            </Button>
                        )
                    }
                >
                    <EntryList
                        kind={kind}
                        rows={rows[kind]}
                        backlogs={states.filter((s) => s.stateGroup === "backlog").length}
                        used={(id) => used(kind, id)}
                        canManage={canManage}
                        busy={write.isPending}
                        move={(from, to) =>
                            start(() => workflow.reorder(rows[kind], kind, from, to))
                        }
                        edit={(entry) => start(() => workflow.setEditing({ kind, entry }))}
                        remove={(entry) => start(() => workflow.setRemoving({ kind, entry }))}
                    />
                </PageOrCard>
            )}
            {kind === "labels" && canManage && missing && (
                <More className="mt-6">
                    <p className="text-sm text-muted">
                        {productName} starts every project with a few labels, such as triage and
                        bug. Bring back the ones that were deleted.
                    </p>
                    <Button
                        size="sm"
                        variant="outline"
                        className="justify-self-start"
                        disabled={write.isPending}
                        onClick={workflow.restoreLabels}
                    >
                        Restore missing default labels
                    </Button>
                </More>
            )}
            {part === "blocked" && <BlockedSettings {...shared} rule={board.data.blockedRule} />}
            {part === "fields" && <FieldSettings {...shared} fields={board.data.fields} />}
            {editing && (
                <EntryForm
                    {...editing}
                    busy={write.isPending}
                    error={write.error}
                    close={() => workflow.setEditing(undefined)}
                    save={(body) => workflow.save(editing.kind, editing.entry, body)}
                />
            )}
            {removing && (
                <RemoveEntry
                    {...removing}
                    used={used(removing.kind, removing.entry.id)}
                    others={states.filter((state) => state.id !== removing.entry.id)}
                    busy={write.isPending}
                    error={write.error}
                    close={() => workflow.setRemoving(undefined)}
                    remove={(stateId) => workflow.remove(removing.kind, removing.entry, stateId)}
                />
            )}
        </div>
    )
}
