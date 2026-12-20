import { itemAt, itemsApi } from "../../../../shared/api/hooks/items"
import { Refused } from "../../../../shared/lib/request"
import { productName } from "../../../../shared/lib/product"

/** Someone else saved the description since it was read; `current` is their text. */
export class Conflict extends Error {
    constructor(readonly current: string) {
        super("Someone else changed this description. Copy your text, then open it again.")
    }
}

/** The files a text shows, as links to file:<id>. */
export const filesShown = (text: string) => [
    ...new Set(Array.from(text.matchAll(/\]\(file:([0-9a-f-]{36})\)/g), (m) => m[1])),
]

/** Saves the description, with the files it shows, if it is still `was`; the error says what the person can do. */
export async function saveDescription(itemURL: string, description: string, was: string) {
    const body = { description, was, files: filesShown(description) }
    try {
        await itemsApi.saveDescription({ ...itemAt(itemURL), body })
    } catch (problem) {
        if (!(problem instanceof Refused) || problem.status === 0 || problem.status >= 500)
            throw Error(
                `Not saved: ${productName} could not be reached. Your draft is kept in this browser.`,
                {
                    cause: problem,
                },
            )
        if (problem.status === 409) throw new Conflict(String(problem.problem?.current ?? ""))
        throw Error("Not saved. Check your project access.", { cause: problem })
    }
}
