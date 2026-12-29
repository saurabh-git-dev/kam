import type {
    SessionEnd,
    SessionStep,
    SessionText,
    SessionThinking,
    SessionThought,
    Step,
} from "@kam/api"
import { useSyncExternalStore } from "react"
import type { QueryClient } from "@tanstack/react-query"
import type { Source } from "./usePointing"
import { stopAnswer } from "../../shared/api/hooks/pilot"
import { productName } from "../../shared/lib/product"

export type { Step }
export type Piece = {
    text?: string
    step?: (Step & { running?: boolean }) | null
    /** A summary of what the model thought. */
    thought?: string
    /** How many milliseconds it thought, which only the live answer knows. */
    took?: number
}
/** `before` is how many questions the chat had, so saved parts of this answer are not shown twice. */
type Answer = {
    question?: string
    before: number
    parts: Piece[]
    /** When the model started to think, while it does. */
    thinkingSince?: number
    stopping: boolean
    /** In research mode, which may run while one other question is answered. */
    research: boolean
    stop: () => void
    /** Stops reading the answer here; kam goes on writing it. */
    leave: () => void
}

// Answers that are still being written. They live outside the page, so opening a source does not stop one.
const running = new Map<string, Answer>()
const watchers = new Set<() => void>()
const watch = (changed: () => void) => {
    watchers.add(changed)
    return () => void watchers.delete(changed)
}
const set = (chat: string, answer?: Answer) => {
    if (answer) running.set(chat, answer)
    else running.delete(chat)
    for (const changed of watchers) changed()
}
export const useAnswer = (chat?: string) =>
    useSyncExternalStore(watch, () => running.get(chat ?? ""))
export const useAnswering = () =>
    useSyncExternalStore(watch, () => [...running.values()].some((answer) => !answer.research))
/** Whether any answer is being written in this tab, research included. */
export const useWorking = () => useSyncExternalStore(watch, () => running.size > 0)
/** Stops reading every answer here, as on signing out. kam finishes them, and they show when a chat is opened again. */
export function leaveAnswers() {
    for (const answer of running.values()) answer.leave()
}

export type Writing = {
    title: string
    before?: string
    selected?: string
    after?: string
    again?: boolean
    look?: boolean
}

/** One line of the answer as it is written: one of SessionQuiet, SessionThinking, SessionThought, SessionText, SessionStep and, last, SessionEnd. */
type Line = Partial<SessionThinking & SessionThought & SessionText & SessionStep & SessionEnd>

function add(parts: Piece[], { text, thought, step, running: busy }: Line): Piece[] {
    const last = parts[parts.length - 1]
    if (thought)
        return last?.thought && last.took === undefined
            ? [...parts.slice(0, -1), { thought: last.thought + thought }]
            : [...parts, { thought }]
    if (text)
        return last?.text
            ? [...parts.slice(0, -1), { text: last.text + text }]
            : [...parts, { text }]
    if (!step) return parts
    const next = { step: { ...step, running: busy } }
    return parts.some((part) => part.step?.id === step.id)
        ? parts.map((part) => (part.step?.id === step.id ? next : part))
        : [...parts, next]
}

/**
 * Sends a question, tries the last one again, or continues its answer after the parts `written` so far.
 * Resolves once kam has accepted it and throws its reason if not.
 * `saved` runs when the answer is over, and the answer stays on screen until it resolves.
 */
export async function ask(
    url: string,
    chat: string,
    body:
        | {
              text: string
              writing?: Writing
              sources?: Source[]
              repositories?: string[]
              files?: string[]
          }
        | { retry: true }
        | { continue: true },
    before: number,
    saved: (interrupted: boolean) => Promise<unknown>,
    research = false,
    written: Piece[] = [],
) {
    const abort = new AbortController()
    const stop = () => {
        const now = running.get(chat)
        if (now) set(chat, { ...now, stopping: true })
        // An answer goes on without this page, so kam ends it and sends what there is.
        void stopAnswer(chat).catch(() => abort.abort())
    }
    const response = await fetch(url + "/messages", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(body),
        signal: abort.signal,
    }).catch(() => {
        throw Error(`Could not reach ${productName}. Try again.`)
    })
    if (!response.ok || !response.body) {
        const problem = await response.json().catch(() => null)
        throw Error(problem?.detail ?? "Something went wrong. Try again.")
    }
    const reader = response.body.pipeThrough(new TextDecoderStream()).getReader()
    set(chat, {
        question: "text" in body ? body.text : undefined,
        before,
        parts: written,
        stopping: false,
        research,
        stop,
        leave: () => abort.abort(),
    })
    void (async () => {
        let rest = ""
        let ended = false
        try {
            while (!ended) {
                const { done, value } = await reader.read()
                if (done) break
                const lines = (rest + value).split("\n")
                rest = lines.pop() ?? ""
                const now = running.get(chat)
                if (!now) break
                let { parts, thinkingSince } = now
                for (const line of lines) {
                    if (!line) continue
                    const part: Line = JSON.parse(line)
                    ended ||= !!part.end
                    parts = add(parts, part)
                    if (part.thinking === undefined) continue
                    const last = parts.at(-1)
                    if (!part.thinking && thinkingSince && last?.thought)
                        parts = [
                            ...parts.slice(0, -1),
                            { ...last, took: Date.now() - thinkingSince },
                        ]
                    thinkingSince = part.thinking ? Date.now() : undefined
                }
                if (parts !== now.parts || thinkingSince !== now.thinkingSince)
                    set(chat, { ...now, parts, thinkingSince })
            }
        } catch {
            // Stopped, or the connection was lost. What kam saved is loaded next.
        }
        await saved(!ended).catch(() => {})
        set(chat)
    })()
}

/**
 * Loads a chat again after an answer. After Stop or a lost connection, kam needs a moment to save what there was.
 * Loading marks the chat as seen, so one that is not on screen is only forgotten, and loads when it is opened.
 */
export async function reloadChat(client: QueryClient, chatKey: string[], interrupted: boolean) {
    for (let i = 0; i < (interrupted ? 8 : 1); i++) {
        if (interrupted) await new Promise((next) => setTimeout(next, 250))
        if (!client.getQueryCache().find({ queryKey: chatKey, exact: true })?.isActive())
            return client.removeQueries({ queryKey: chatKey, exact: true })
        await client.refetchQueries({ queryKey: chatKey, exact: true })
        const last = client
            .getQueryData<{ messages: { role: string; ending?: string }[] }>(chatKey)
            ?.messages.at(-1)
        if (last?.role === "assistant" && (last.ending || !interrupted)) return
    }
}
