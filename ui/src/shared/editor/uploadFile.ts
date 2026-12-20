/** A draft is only listed once text that shows it is saved. */
export async function uploadFile(base: string, file: File, options: Record<string, string> = {}) {
    if (file.size > 200_000_000) throw new Error(file.name + " is larger than 200 MB.")
    const query = new URLSearchParams({
        ...options,
        name: file.name,
        modified: String(file.lastModified),
    })
    const response = await fetch(base + "/attachments?" + query, { method: "POST", body: file })
    if (!response.ok)
        throw new Error(
            response.status === 413
                ? file.name + " is larger than 200 MB."
                : "Could not upload " + file.name + ". Check its name and your project access.",
        )
    return ((await response.json()) as { id: string }).id
}
