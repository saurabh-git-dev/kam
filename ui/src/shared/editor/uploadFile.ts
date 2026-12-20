/** A draft is only listed once text that shows it is saved. */
export const uploadFile = (base: string, file: File, options: Record<string, string> = {}) =>
    send(base + "/attachments", file, options)

/** A file pasted into text: the writer's own draft, linked to no item until a text that shows it is saved (ATL-296). */
export const uploadDraft = (file: File) => send("/api/v1/files", file)

async function send(address: string, file: File, options: Record<string, string> = {}) {
    if (file.size > 200_000_000) throw new Error(file.name + " is larger than 200 MB.")
    const query = new URLSearchParams({
        ...options,
        name: file.name,
        modified: String(file.lastModified),
    })
    const response = await fetch(address + "?" + query, { method: "POST", body: file })
    if (!response.ok)
        throw new Error(
            response.status === 413
                ? file.name + " is larger than 200 MB."
                : "Could not upload " + file.name + ". Check its name and your project access.",
        )
    return ((await response.json()) as { id: string }).id
}
