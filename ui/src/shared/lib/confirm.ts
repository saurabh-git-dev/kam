// Asking before something happens, apart from the dialog that asks, which loads after the first screen.

export type Question = {
    title: string
    about?: string
    action: string
    danger?: boolean
    /** A second way to go on, shown before the main one. */
    other?: { action: string; go: () => unknown }
    cancel?: string
    /** Runs when the person goes back, or closes the question. */
    stay?: () => unknown
    list?: string[]
}

type Show = (question: Question, go: () => unknown) => void

let show: Show | undefined

export const setShow = (next: Show | undefined) => void (show = next)

/** Asks before something happens. `go` runs only when the person agrees. */
export const confirm = (question: Question, go: () => unknown) => show?.(question, go)
