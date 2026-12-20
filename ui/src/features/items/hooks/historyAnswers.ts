// The item's Comments and Activities answers, as the rows the panel draws. Each answer's object carries its own data;
// the panel's rows are one shape for comments and changes.
import type { Activity, Comment } from "@kam/api"
import type { Reply } from "../../pilot/PilotReply"
import { fileRow } from "./itemAnswer"
import type { Entry } from "../components/ItemPanel/context"

/** A line of the log as a row of the Activities tab. */
export function activityRow(entry: Activity): Entry {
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

/** A deleted comment, for the line that keeps its place in its thread. mine: the reader may bring it back. */
export type DeletedLine = {
    id: number
    replyTo: number | null
    createdAt: string
    deletedAt: string
    author: string
    deletedBy: string
    mine: boolean
}

/** The comments of the pages read, as the rows, the deleted lines, the reactions and Pilot's answers the tab draws. */
export function commentParts(comments: Comment[]) {
    const rows: Entry[] = []
    const deleted: DeletedLine[] = []
    for (const one of comments) {
        if (one.deleted) {
            deleted.push({
                id: one.id,
                replyTo: one.replyTo,
                createdAt: one.createdAt,
                deletedAt: one.deleted.at,
                author: one.author.name,
                deletedBy: one.deleted.by?.name ?? "",
                mine: one.can.restore,
            })
            continue
        }
        rows.push({
            id: one.id,
            replyTo: one.replyTo,
            answers: one.answers,
            field: "comment",
            at: one.createdAt,
            via: one.via,
            editedAt: one.editedAt,
            name: one.author.name,
            actorId: one.author.id,
            onBehalfOf: one.onBehalfOf?.name ?? "",
            oldPerson: "",
            newPerson: "",
            mine: one.can.edit,
            commentId: one.id,
            commentGone: false,
            descriptionVersion: 0,
            oldValue: "",
            textChange: "",
            newValue: one.body ?? "",
        })
    }
    const byId = new Map(comments.map((one) => [one.id, one]))
    // An earlier answer to a question that Pilot answered again is still Pilot's, asked by who wrote the question.
    const earlier: Reply[] = comments.flatMap((one) => {
        const question = one.fromPilot && one.answers ? byId.get(one.answers) : undefined
        if (!question || question.pilot?.answerId === one.id) return []
        const asked = question.pilot?.askedBy ?? question.author
        return [
            {
                questionId: question.id,
                answerId: one.id,
                personId: asked.id,
                person: asked.name,
                status: "done",
                message: "",
                chat: "",
                suggests: false,
                privateAnswer: "",
            },
        ]
    })
    const pilot: Reply[] = comments.flatMap((one) =>
        one.pilot
            ? [
                  {
                      questionId: one.id,
                      answerId: one.pilot.answerId,
                      personId: one.pilot.askedBy.id,
                      person: one.pilot.askedBy.name,
                      status: one.pilot.status,
                      message: one.pilot.message ?? "",
                      chat: one.pilot.chat ?? "",
                      suggests: one.pilot.suggests,
                      privateAnswer: one.pilot.privateAnswer ?? "",
                  },
              ]
            : [],
    )
    return {
        rows,
        deleted,
        pilot: [...pilot, ...earlier],
        reactions: new Map(comments.map((one) => [one.id, one.reactions])),
        revised: comments.filter((one) => one.versions > 1).map((one) => one.id),
        files: comments.flatMap((one) => one.files.map((file) => fileRow(file, one.id))),
    }
}
