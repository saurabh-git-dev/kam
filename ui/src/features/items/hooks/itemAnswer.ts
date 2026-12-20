// The item answer, as the rows the item panel and the card read. The answer groups what belongs together; the panel
// still reads flat rows, the item's own files and the comments' files in one list.
import type { ItemAnswer, ItemFile, ModelFile } from "@kam/api"
import type { Attachment } from "../../../shared/files/Attachments/kinds"

/** A file as the panel lists it. standalone: the description does not show it, so the list of files does. */
export type DetailFile = Attachment & { uploadedBy: string; standalone: boolean }

/** A link of the item, as its row shows it. */
export type DetailLink = {
    id: string
    title: string | null
    url: string
    addedBy: string
    createdAt: string
}

/** A file of a comment or of the item, as the panel lists it. */
export function fileRow(file: ModelFile, commentId: number, inline = false): DetailFile {
    return {
        id: file.id,
        fileName: file.name,
        sizeBytes: file.size,
        mediaType: file.type,
        sha256: file.sha256,
        modifiedMs: file.modifiedMs,
        uploader: file.addedBy.name,
        uploadedBy: file.addedBy.id,
        createdAt: file.addedAt,
        commentId,
        missing: file.missing,
        standalone: !inline,
    }
}

/** The item at an address, as the panel reads it. */
export function detailOf(answer: ItemAnswer, commentFiles: DetailFile[] = []) {
    const { item } = answer
    return {
        item: {
            id: item.id,
            key: item.key,
            number: item.number,
            title: item.title,
            description: item.description.text,
            priority: item.priority,
            stateId: item.stateId,
            startDate: item.startDate ?? "",
            dueDate: item.dueDate ?? "",
            snoozedUntil: item.snoozedUntil,
            createdAt: item.createdAt,
            updatedAt: item.updatedAt,
            archivedAt: item.archivedAt,
            createdBy: item.createdBy.name,
            createdById: item.createdBy.id,
            assigneeIds: item.assignees.map((one) => one.id),
            watching: item.watching,
            watchers: item.watchers.map((one) => one.name),
        },
        assigned: item.labels,
        /** Whether the description has more than one version, which its menu offers to show. */
        revised: item.description.versions > 1,
        attachmentsEnabled: answer.attachments.enabled,
        attachments: [
            ...answer.attachments.files.map((file: ItemFile) => fileRow(file, 0, file.inline)),
            ...commentFiles,
        ],
        links: answer.attachments.links.map((link): DetailLink => ({
            id: link.id,
            title: link.name,
            url: link.url,
            addedBy: link.addedBy.name,
            createdAt: link.addedAt,
        })),
        relations: answer.relations.map((one) => ({
            id: one.id,
            kind: one.kind,
            outgoing: one.outgoing,
            directed: one.directed,
            locked: one.locked,
            otherId: one.item.id,
            number: one.item.number,
            title: one.item.title,
            otherKey: one.item.key.slice(0, one.item.key.lastIndexOf("-")),
            canEditOther: one.canEdit,
        })),
        counts: answer.counts,
        can: answer.can,
    }
}
export type Detail = ReturnType<typeof detailOf>
