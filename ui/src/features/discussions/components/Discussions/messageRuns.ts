import type { Message } from "@kam/api"
import { dayOnly } from "../../../../shared/lib/dates"

/** One message in a row of its own, or the entries kam posted about one work item, which show as one card. */
export type Run =
    | { kind: "message"; message: Message; continued: boolean }
    | { kind: "item"; entries: Message[] }

/** How long after a message the next one of its author still shows under the same face and name. */
const together = 5 * 60_000

const writer = (message: Message) =>
    message.author.personId ?? message.author.kind + ":" + message.author.name

/** Whether a message goes on where the one above it stopped: the same author, soon after, on the same day. */
export function continues(above: Message | undefined, message: Message) {
    if (!above || above.aboutItem || message.aboutItem || writer(above) !== writer(message))
        return false
    const later = Date.parse(message.sentAt) - Date.parse(above.sentAt)
    return later >= 0 && later < together && dayOnly(above.sentAt) === dayOnly(message.sentAt)
}

/** What names the work item of an entry: the item, or for a reader who may not open it the line that names it. */
const about = (entry: Message) =>
    entry.item ? entry.item.projectKey + "-" + entry.item.number : entry.text.split("\n", 1)[0]

/** The messages as they show, in order: entries about the same work item that follow each other are one card. */
export function runsOf(messages: Message[]): Run[] {
    const runs: Run[] = []
    messages.forEach((message, i) => {
        const last = runs.at(-1)
        if (!message.aboutItem)
            runs.push({ kind: "message", message, continued: continues(messages[i - 1], message) })
        else if (last?.kind === "item" && about(last.entries[0]) === about(message))
            last.entries.push(message)
        else runs.push({ kind: "item", entries: [message] })
    })
    return runs
}

const filesLine = /(?:^|\n+)(Files?: [^\n]+)$/

/** A message's text apart from the line that names its files, which kam writes last. */
export function textAndFiles(text: string): [text: string, files: string] {
    const found = filesLine.exec(text)
    return found ? [text.slice(0, found.index), found[1]] : [text, ""]
}
