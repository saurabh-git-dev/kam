// Asking before something happens, apart from the dialog that asks, which loads after the first screen (ATL-234 P10).

export type Question = {
    title: string
    about?: string
    /** The text of the button that goes on, such as "Remove". */
    action: string
    /** For what takes something away. */
    danger?: boolean
    /** A second way to go on, shown before the main one. */
    other?: { action: string; go: () => unknown }
    /** The text of the button that goes back, "Cancel" if not given. */
    cancel?: string
    /** Runs when the person goes back, or closes the question. */
    stay?: () => unknown
    /** Names the question is about, listed under it. */
    list?: string[]
}

type Show = (question: Question, go: () => unknown) => void

let show: Show | undefined

/** Used by the dialog: how to show a question while it is on the page. */
export const setShow = (next: Show | undefined) => void (show = next)

/** Asks before something happens. `go` runs only when the person agrees. */
export const confirm = (question: Question, go: () => unknown) => show?.(question, go)
