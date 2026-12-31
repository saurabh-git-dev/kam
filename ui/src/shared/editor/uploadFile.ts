import { Refused, refusal, unreachable } from "../lib/request"

/** A draft is only listed once text that shows it is saved. */
export const uploadFile = (base: string, file: File, options: Record<string, string> = {}) =>
    send(base + "/attachments", file, options)

/** A file pasted into text: the writer's own draft, linked to no item until a text that shows it is saved. */
export const uploadDraft = (file: File) => send("/api/v1/files", file)

async function send(address: string, file: File, options: Record<string, string> = {}) {
    if (file.size > 200_000_000) throw new Error(file.name + " is larger than 200 MB.")
    const query = new URLSearchParams({
        ...options,
        name: file.name,
        modified: String(file.lastModified),
    })
    const response = await fetch(address + "?" + query, { method: "POST", body: file }).catch(
        () => {
            throw unreachable()
        },
    )
    if (response.status === 413) throw new Refused(413, file.name + " is larger than 200 MB.")
    if (!response.ok) {
        const refused = await refusal(response)
        throw new Refused(
            refused.status,
            "Could not upload " + file.name + ". " + refused.message,
            refused.problem,
        )
    }
    return ((await response.json()) as { id: string }).id
}
