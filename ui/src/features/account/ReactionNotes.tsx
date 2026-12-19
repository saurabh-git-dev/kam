import { useQuery } from "@tanstack/react-query"
import {
    inboxKeys,
    reactionNotesOptions,
    setReactionNotesOptions,
} from "../../shared/api/hooks/inbox"
import { useAction } from "../../shared/api/useAction"
import { ErrorText } from "../../shared/components/ErrorText"
import { LoadingRows } from "../../shared/components/Loading"
import { SwitchRow } from "../settings/SettingsParts"

/** Whether the inbox tells the person when someone reacts to one of their comments. */
export function ReactionNotes({ workspace }: { workspace: string }) {
    const notes = useQuery(reactionNotesOptions(workspace))
    const save = useAction(setReactionNotesOptions(), [inboxKeys.reactionNotes(workspace)])
    if (notes.error) return <ErrorText error={notes.error} />
    if (!notes.data) return <LoadingRows label="Loading the setting for reactions" rows={1} />
    return (
        <div className="rounded-lg border bg-panel">
            <SwitchRow
                name="Reactions to my comments"
                about="A note in your inbox when someone reacts to a comment of yours. Only the inbox tells you."
                checked={notes.data.enabled}
                disabled={save.isPending}
                onChange={(on) => save.mutate(on)}
            />
            <ErrorText error={save.error} className="px-4 pb-3 text-xs text-red-600" />
        </div>
    )
}
