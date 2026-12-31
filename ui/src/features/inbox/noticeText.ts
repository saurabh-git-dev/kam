import type { ListInboxRow } from "@kam/api"
import { dayText, fullText } from "../../shared/lib/dates"

/** An inbox entry; tabs opened before the names changed also read actor. */
export type Notice = ListInboxRow & { actor?: string }
export const itemKey = (n: Notice) => n.projectKey + "-" + n.number
/** The entry told as the run of unread changes it ends, from the old value the run started at. */
export const asRun = (n: Notice): Notice => ({
    ...n,
    oldValue: n.runOldValue,
    oldColor: n.runOldColor,
    oldIcon: n.runOldIcon,
})
const itemAddress = (n: Notice) =>
    "/projects/" + encodeURIComponent(n.projectKey) + "?item=" + itemKey(n)
/** A comment, or a reaction to one, opens at the comment. */
export const itemPath = (n: Notice) =>
    itemAddress(n) +
    (n.field === "comment" || n.field === "reaction" ? "&tab=comments#comment-" + n.commentId : "")
/**
 * Where an entry for these changes of one item leads, newest first. With several unread comments it names none: the
 * inbox may not list them all, and the item opens at the first unread one by itself.
 */
export function groupPath(group: Notice[]) {
    const newest = group[0]
    const unread = group.filter((one) => one.field === "comment" && !one.seen)
    if (newest.field === "comment" && unread.length > 1)
        return itemAddress(newest) + "&tab=comments"
    return itemPath(newest)
}
function display(field: string, value: string) {
    if (!value) return ""
    if (field === "priority")
        return value === "none" ? "No priority" : value[0].toUpperCase() + value.slice(1)
    if (field.endsWith(" date") && /^\d{4}-\d{2}-\d{2}$/.test(value)) return dayText(value)
    return value
}
function assigning(before: string, after: string) {
    if (after) return "assigned " + after
    if (before) return "unassigned " + before
    return "changed the assignees"
}

function commenting(n: Notice) {
    if (n.mentioned) return "mentioned you"
    return n.reply ? "replied to a comment" : "commented"
}

const plain = (text: string) =>
    text
        .replace(/!?(?:\[([^\]]+)\])\([^)]+\)/g, "$1")
        .replace(/[*_`]+/g, "")
        .replace(/\s+/g, " ")
        .trim()

export function describe(n: Notice) {
    const before = display(n.field, n.oldValue)
    const after = display(n.field, n.newValue)
    if (n.reaction)
        return { action: "reacted " + n.reaction + " to your comment", excerpt: plain(after) }
    switch (n.field) {
        case "assignee":
        case "also assigned":
            return { action: assigning(before, after) }
        case "created":
            return { action: "created this item and assigned it to you" }
        case "comment":
            return {
                action: commenting(n),
                excerpt: plain(after),
            }
        case "blocked":
            return {
                action:
                    after === "unblocked" ? "removed the last blocker" : "blocked this item again",
            }
        case "reminder":
            return {
                action:
                    after === "overdue"
                        ? "reminds you that this was due " +
                          dayText(n.oldValue) +
                          " and is not done yet"
                        : "reminds you that this is due " + dayText(n.oldValue),
            }
        case "merge":
            return { action: "· merged, but other work still blocks this" }
        case "archive":
            return { action: after ? "archived this item" : "restored this item" }
        case "snooze":
            return {
                action: after ? "snoozed this item until " + fullText(after) : "removed the snooze",
            }
        case "label":
            return {
                action: (after ? "added the label " : "removed the label ") + (after || before),
            }
        case "description":
            if (n.mentioned) return { action: "mentioned you in the description" }
            return { action: after ? "updated the description" : "cleared the description" }
        case "state":
        case "priority":
        case "title":
        case "start date":
        case "due date":
        case "cycle":
        case "module":
            return {
                action: "changed the " + (n.field === "state" ? "status" : n.field),
                before: before || "None",
                after: after || "None",
            }
        default:
            if (n.field.startsWith("field:"))
                return {
                    action: "changed " + n.field.slice(6),
                    before: before || "empty",
                    after: after || "empty",
                }
            return { action: "updated this item" }
    }
}
export function sentence(n: Notice) {
    const { action, excerpt, before, after } = describe(n)
    const who = n.actorName?.trim() || n.actor?.trim() || "A team member"
    if (before) return who + " " + action + " from " + before + " to " + after
    return who + " " + action + (excerpt ? " — " + excerpt : "")
}
export function groupByItem(rows: Notice[]) {
    const groups = new Map<string, Notice[]>()
    for (const row of rows) {
        const group = groups.get(row.itemId)
        if (group) group.push(row)
        else groups.set(row.itemId, [row])
    }
    return Array.from(groups.values())
}
