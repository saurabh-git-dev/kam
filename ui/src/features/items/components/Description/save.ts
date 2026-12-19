import { itemAt, itemsApi } from "../../../../shared/api/hooks/items"
import { Refused } from "../../../../shared/lib/request"
import { productName } from "../../../../shared/lib/product"

/** Someone else saved the description since it was read; `current` is their text. */
export class Conflict extends Error {
    constructor(readonly current: string) {
        super("Someone else changed this description. Copy your text, then open it again.")
    }
}

/** Saves the description if it is still `was`; the error says what the person can do. */
export async function saveDescription(itemURL: string, description: string, was: string) {
    const body = { description, was }
    try {
        await itemsApi.saveDescription(
            { ...itemAt(itemURL), body },
            // Lets the last save finish when the page is closed. Browsers only allow it for small requests.
            { keepalive: JSON.stringify(body).length < 20_000 },
        )
    } catch (problem) {
        if (!(problem instanceof Refused) || problem.status === 0 || problem.status >= 500)
            throw Error(`Not saved. ${productName} will try again soon.`, { cause: problem })
        if (problem.status === 409) throw new Conflict(String(problem.problem?.current ?? ""))
        throw Error("Not saved. Check your project access.", { cause: problem })
    }
}
