import { productName } from "./product"

/** A field that kam refused, as a JSON pointer into what was sent ("#/title") and what to change. */
type FieldError = { pointer: string; detail: string }

/** Every error answer of kam (RFC 9457). detail is the sentence to show; code is stable for programs. */
type Problem = {
    type?: string
    title?: string
    status?: number
    detail?: string
    code?: string
    requestId?: string
    errors?: FieldError[]
    [extra: string]: unknown
}

/** A request kam refused, or could not get to (status 0). */
export class Refused extends Error {
    constructor(
        public status: number,
        message: string,
        public problem: Problem | null = null,
    ) {
        super(message)
    }

    get code() {
        return this.problem?.code
    }

    /** kam wants the person to confirm that it is them first; the action may then be tried again. */
    get prove() {
        return this.problem?.prove === true
    }

    /** The refused fields by name: a pointer "#/name" gives name. */
    get fields(): Record<string, string> {
        const fields: Record<string, string> = {}
        for (const one of this.problem?.errors ?? [])
            fields[one.pointer.replace(/^#\//, "")] ||= one.detail
        return fields
    }
}

/** kam could not be reached or is busy, so the same request may work a moment later. */
export const mayPass = (problem: unknown) =>
    problem instanceof Refused &&
    (problem.status === 0 || problem.status === 429 || problem.status >= 500)

export const unreachable = () =>
    new Refused(0, `${productName} cannot be reached. Check your connection and try again.`)

function problemText(problem: unknown, fallback: string): string {
    const p = problem as (Problem & { message?: string }) | null
    return (typeof p?.detail === "string" && p.detail) || p?.message || fallback
}

/** Turns an answer that was not ok into a Refused: the generated client does (shared/api/client.ts), and code that calls fetch itself. */
export async function refusal(
    response: Response,
    fallback = "That did not work. Try again in a moment.",
) {
    const problem: Problem | null = await response.json().catch(() => null)
    return new Refused(response.status, problemText(problem, fallback), problem)
}

/**
 * Shows the fields kam refused next to themselves in the form, with the browser's own message, and gives the
 * problem text for anything that has no field. Clears each mark when that field changes.
 */
export function markFields(form: HTMLFormElement | null, problem: unknown): string {
    if (!(problem instanceof Refused) || !form)
        return problem instanceof Error ? problem.message : String(problem)
    let first: HTMLInputElement | null = null
    const rest: string[] = []
    for (const [name, detail] of Object.entries(problem.fields)) {
        const field = form.elements.namedItem(name)
        if (!(
            field instanceof HTMLInputElement ||
            field instanceof HTMLTextAreaElement ||
            field instanceof HTMLSelectElement
        )) {
            rest.push(detail)
            continue
        }
        field.setCustomValidity(detail)
        field.setAttribute("aria-invalid", "true")
        field.addEventListener(
            "input",
            () => {
                field.setCustomValidity("")
                field.removeAttribute("aria-invalid")
            },
            { once: true },
        )
        first ??= field as HTMLInputElement
    }
    first?.reportValidity()
    return first ? rest.join(" ") : problem.message
}
