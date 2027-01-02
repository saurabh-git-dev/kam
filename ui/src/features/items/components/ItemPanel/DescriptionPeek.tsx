import { Pencil } from "@kam/ui/icons"
import { EditableText } from "../../../../shared/editor/EditableText"
import { Tool } from "../../../../shared/files/Attachments/Tool"
import { usePanel } from "./context"
import { postBody, postHead } from "./styles"

/**
 * The description at the top of Activity while the item has no comment yet, to read only: a click on it, or Edit,
 * opens the Description tab in the editor. Without a description it is only a link to write one, for someone who may.
 */
export function DescriptionPeek() {
    const { detail, canEdit, editDescription } = usePanel()
    if (!detail) return null
    const text = detail.description.trim() ? detail.description : ""
    if (!text)
        return canEdit ? (
            <button
                type="button"
                className="mb-3 rounded-sm text-sm font-medium text-primary-text focus-ring hover:underline"
                onClick={editDescription}
            >
                Add a description
            </button>
        ) : null
    return (
        <article aria-label="Description" className="mb-3 rounded-lg border border-line bg-panel">
            <div className={postHead}>
                <h3 className="flex-1 font-semibold text-ink">Description</h3>
                {canEdit && (
                    <Tool name="Edit the description" tip="Edit" onClick={editDescription}>
                        <Pencil />
                    </Tool>
                )}
            </div>
            <div className={postBody}>
                <EditableText text={text} edit={canEdit ? editDescription : undefined} />
            </div>
        </article>
    )
}
