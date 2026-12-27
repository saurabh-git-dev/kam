import { productName } from "./product"
import { Refused } from "./request"

// The session is in cookies that the page cannot read. The server sets this one beside them, with no secret in it,
// so a browser without a session shows the sign-in without asking who is there first.
const mark = productName + "_signed_in"

const marked = () => document.cookie.split("; ").some((one) => one.startsWith(mark + "="))

/** Asks who is signed in only where a session may be; without the mark it is refused as the server would, with 401. */
export async function whenSignedIn<T>(ask: () => Promise<T>): Promise<T> {
    if (!marked()) throw new Refused(401, "Sign in first.")
    try {
        return await ask()
    } catch (error) {
        // A mark with no session behind it would ask again on every load.
        if (error instanceof Refused && error.status === 401)
            document.cookie = mark + "=; path=/; max-age=0"
        throw error
    }
}
