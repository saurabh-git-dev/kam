// The item's Comments and Activity answers, as the rows the panel draws. Each answer's object carries its own data;
// the panel's rows are one shape for comments and changes.
import type { ActivityEntry } from "@kam/api"
import type { Entry } from "../components/ItemPanel/context"

/** A line of the log as a row of the Activity tab. */
export function activityRow(entry: ActivityEntry): Entry {
    const added = entry.people?.added[0]
    const removed = entry.people?.removed[0]
    const comment = entry.comment
    return {
        id: entry.id,
        replyTo: comment?.replyTo ?? null,
        answers: null,
        field: entry.kind,
        at: entry.at,
        via: entry.via,
        editedAt: null,
        name: entry.actor.name,
        actorId: entry.actor.id,
        onBehalfOf: entry.onBehalfOf?.name ?? "",
        oldPerson: removed?.id ?? "",
        newPerson: added?.id ?? "",
        mine: false,
        onBehalfOfId: entry.onBehalfOf?.id ?? null,
        commentId: comment?.id ?? null,
        commentGone: comment?.deleted ?? false,
        descriptionVersion: entry.description?.version ?? 0,
        oldValue: entry.people ? (removed?.name ?? "") : (entry.code?.kind ?? entry.from ?? ""),
        textChange: entry.description?.change ?? "",
        newValue: entry.people
            ? (added?.name ?? "")
            : comment
              ? String(comment.id)
              : (entry.code?.change ?? entry.to ?? ""),
    }
}
