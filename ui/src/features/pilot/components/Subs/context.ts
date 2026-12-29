import type { Advice, SessionFacts } from "@kam/api"
import { createContext, use } from "react"

/** What the cards of a thread read: the session's sub sessions as they stand now, and how one is opened. */
export type SubsValue = {
    /** Undefined until the list is read. */
    subs?: SessionFacts[]
    open: (sub: string) => void
    /** Shows one question to the advisor with its answer. */
    advise: (advice: Advice) => void
}

export const SubsContext = createContext<SubsValue | null>(null)

export const useSubsContext = () => use(SubsContext)
