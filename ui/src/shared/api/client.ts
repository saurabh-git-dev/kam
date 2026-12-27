// The one setup of kam's generated API client (@kam/api). Every call goes through kam's own problem handling:
// a refusal throws a Refused with kam's words and its field errors, as request() does, and a call that can't reach
// kam throws a Refused with status 0.
import { Configuration, type Middleware } from "@kam/api"
import { Refused, refusal } from "../lib/request"
import { productName } from "../lib/product"

/** How long a call waits for kam, and how long Pilot's calls wait: longer than the server waits for the model.
 *  An item's summary can take up to ten calls of the model, one after the other. */
const timeouts = { brief: 15_000, normal: 20_000, slow: 110_000, parts: 930_000 }

/** Options for a call that may take long, such as Pilot's, keeping TanStack Query's own signal. */
export function slow(signal?: AbortSignal): RequestInit {
    return {
        signal: AbortSignal.any([...(signal ? [signal] : []), AbortSignal.timeout(timeouts.slow)]),
    }
}

/** Options for the call that the whole app waits for, keeping TanStack Query's own signal. */
export const brief = (signal: AbortSignal): RequestInit => ({
    signal: AbortSignal.any([signal, AbortSignal.timeout(timeouts.brief)]),
})

/** Options for the one call that may read a long discussion in parts. */
export const inParts = (): RequestInit => ({ signal: AbortSignal.timeout(timeouts.parts) })

const problems: Middleware = {
    async pre({ url, init }) {
        return {
            url,
            init: { ...init, signal: init.signal ?? AbortSignal.timeout(timeouts.normal) },
        }
    },
    async onError({ error }) {
        if (error instanceof DOMException && error.name === "AbortError") throw error
        throw new Refused(
            0,
            `${productName} cannot be reached. Check your connection and try again.`,
        )
    },
    async post({ response }) {
        if (!response.ok) throw await refusal(response)
        return response
    },
}

export const configuration = new Configuration({
    basePath: "",
    credentials: "same-origin",
    middleware: [problems],
})
