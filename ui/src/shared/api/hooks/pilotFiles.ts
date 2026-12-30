import type { Field } from "@kam/api"
import { slow } from "../client"
import { pilotApi } from "./pilot"

/** The most that one file added to a question may hold, and how many one question takes. */
export const maxSessionFileBytes = 25 * 1024 * 1024
export const maxSessionFiles = 10

/** Keeps a file in the person's own chat, for the next question. Returns its id. */
export async function addSessionFile(session: string, file: File) {
    if (file.size > maxSessionFileBytes) throw new Error(file.name + " is larger than 25 MB.")
    return (await pilotApi.addSessionFile({ session, name: file.name, body: file }, slow())).id
}

export const sessionFileURL = (session: string, file: string) =>
    `/api/v1/pilot/sessions/${session}/files/${file}`

/** Where a file that a suggestion attaches can be opened: in the chat, or on the work it comes from. */
export function suggestedFileURL(session: string, field: Field) {
    const from = field.file
    if (!from?.project) return sessionFileURL(session, field.new)
    return `/api/v1/projects/${from.project}/items/${from.item}/attachments/${field.new}`
}
