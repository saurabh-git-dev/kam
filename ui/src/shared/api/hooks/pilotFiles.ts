// Files of Pilot's chats: those the person adds to a question, and those a suggestion attaches.
import type { Field } from "@kam/api"
import { slow } from "../client"
import { pilotApi } from "./pilot"

/** The most that one file added to a question may hold, and how many one question takes. */
export const maxChatFile = 25 * 1024 * 1024
export const maxChatFiles = 10

/** Keeps a file in the person's own chat, for the next question. Returns its id. */
export async function addChatFile(chat: string, file: File) {
    if (file.size > maxChatFile) throw new Error(file.name + " is larger than 25 MB.")
    return (await pilotApi.addChatFile({ chat, name: file.name, body: file }, slow())).id
}

export const chatFileURL = (chat: string, file: string) => `/api/v1/ai/chats/${chat}/files/${file}`

/** Where a file that a suggestion attaches can be opened: in the chat, or on the work it comes from. */
export function suggestedFileURL(chat: string, field: Field) {
    const from = field.file
    if (!from?.project) return chatFileURL(chat, field.new)
    return `/api/v1/projects/${from.project}/items/${from.item}/attachments/${field.new}`
}
