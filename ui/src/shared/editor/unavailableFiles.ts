import { checkTextFiles } from "../api/hooks/wiki"
import { confirm } from "../lib/confirm"
import { mayPass } from "../lib/request"
import { filesShown } from "./filesText"

/** The name a text gives a file it shows: the image's alt text, or "an image" without one. */
export function fileNameIn(text: string, id: string) {
    const shown = text.match(new RegExp(String.raw`\[([^\]]*)\]\(file:${id}\)`))
    return shown?.[1].trim() || "an image"
}

/**
 * Asks before saving a text with files that won't show at `at`: copied from a place the writer can't open, deleted,
 * or someone else's draft. Saving anyway keeps the text as written. Without such files it says go on at once.
 */
export async function saveWithFiles(text: string, at: { item?: string; page?: string }) {
    if (!text.includes("](file:")) return true
    const { files } = await checkTextFiles(text, at)
    const gone = files.filter((file) => file.use === "unavailable").map((file) => file.id)
    if (!gone.length) return true
    const one = gone.length === 1
    return new Promise<boolean>((answer) =>
        confirm(
            {
                title: one ? "One file won’t show here" : "Some files won’t show here",
                about:
                    (one
                        ? "An image in this text can’t be added here. It"
                        : `${gone.length} images in this text can’t be added here. They`) +
                    " may have been copied from an item you can’t open, or deleted. After saving, " +
                    (one ? "it shows" : "they show") +
                    " as File unavailable. Other images are added here as usual.",
                list: gone.map((id) => fileNameIn(text, id)),
                cancel: "Go back and edit",
                action: "Save anyway",
                stay: () => answer(false),
            },
            () => answer(true),
        ),
    )
}

/**
 * The same for a text that is sent later, of which `own` files were pasted here and need no asking. Without a
 * connection nobody can say which files won't show, and the text goes on.
 */
export async function mayHandOver(text: string, at: { item?: string }, own: number) {
    if (filesShown(text).length === own) return true
    try {
        return await saveWithFiles(text, at)
    } catch (problem) {
        if (mayPass(problem)) return true
        throw problem
    }
}
