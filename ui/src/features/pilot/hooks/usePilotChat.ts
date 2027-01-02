import type { ChangeSessionInput } from "@kam/api"
import { useEffect, useLayoutEffect, useRef, useState } from "react"
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { useRouter } from "@tanstack/react-router"
import {
    changeSession,
    compactSession,
    newSession,
    pilotKeys,
    removeSession,
    showSessionOptions,
    stopAnswer,
    waitSession,
} from "../../../shared/api/hooks/pilot"
import { addSessionFile } from "../../../shared/api/hooks/pilotFiles"
import { useAction } from "../../../shared/api/useAction"
import { pilotFinishedAway } from "../../../shared/lively/favicon"
import { ask, reloadChat, useAnswer, useAnswering } from "../pilotAnswer"
import { kindOf } from "../Research"
import { usePilotStatus } from "../usePilotStatus"
import { useChatModel } from "./useChatModel"
import { useSubs } from "./useSubs"
import type { Source } from "../usePointing"
import { chatAddress, pilotHere, sessionsIn } from "../../../shared/lib/chatAddress"

/** What the address opens: a session and maybe one of its sub sessions, or a new session about an item. */
export function placeOf(pathname: string, search: string) {
    const params = new URLSearchParams(search)
    const { session: id, sub } = sessionsIn(pathname)
    const about = params.get("item")?.toUpperCase() ?? ""
    return {
        id,
        about,
        project: params.get("project") ?? (about ? about.split("-")[0] : ""),
        /** A search for a cause or a plan for the item, which starts in research mode. */
        start: about && kindOf(params.get("start")),
        /** A sub session of the chat, open beside it. */
        sub,
        /** Changes when another chat is opened, so the screen starts again. */
        opened: id ?? search,
    }
}
export type Place = ReturnType<typeof placeOf>

export function usePilotChat(workspace: string, place: Place, sent: () => void) {
    const { id, about, start, project } = place
    const router = useRouter()
    const client = useQueryClient()
    const ai = usePilotStatus(workspace)
    const chatKey = pilotKeys.session(workspace, id ?? "")
    const chats = pilotKeys.sessions(workspace)
    const chat = useQuery({
        ...showSessionOptions(workspace, id ?? ""),
        enabled: !!id,
        // A message that waits is answered without this page, so the chat is read again until its answer is there.
        refetchInterval: ({ state: { data } }) =>
            data?.working || data?.messages.some((entry) => entry.waiting) ? 3000 : false,
    })
    // Loading the chat marked it as seen, which the list shows once it is read again.
    const { isFetchedAfterMount: opened } = chat
    const busy = chat.data?.working
    useEffect(() => {
        if (opened) void client.invalidateQueries({ queryKey: pilotKeys.sessions(workspace) })
    }, [client, workspace, opened, busy])
    const answer = useAnswer(id)
    // Its sub sessions, as they stand now: their cards, and the result each hands over, follow this list.
    const subs = useSubs(workspace, id, !!answer || !!chat.data?.working)
    const answering = useAnswering()
    const projects = ai.data?.projects.filter((p) => p.mode !== "off") ?? []
    const messages = chat.data?.messages ?? []
    const entries = messages.filter((entry) => !entry.waiting)
    /** What the person wrote while Pilot answered. The next answer takes all of it. */
    const waiting = messages.filter((entry) => entry.waiting)
    const chosen = useChatModel(
        ai.data?.models ?? [],
        ai.data?.chatDefault,
        chat.data,
        place.opened,
    )

    // Research mode for the next message: the person's choice here, else the chat's last one.
    const [picked, setPicked] = useState<{ opened: string; on: boolean }>()
    const research =
        picked?.opened === place.opened ? picked.on : id ? !!chat.data?.research : !!start
    const setResearch = (on: boolean) => setPicked({ opened: place.opened, on })
    // The web, the same way: off until the person turns it on, and only where the workspace allows it.
    const [webPicked, setWebPicked] = useState<{ opened: string; on: boolean }>()
    const web =
        !!ai.data?.web &&
        (webPicked?.opened === place.opened ? webPicked.on : !!id && !!chat.data?.web)
    const setWeb = (on: boolean) => setWebPicked({ opened: place.opened, on })

    // What a new chat may use. It starts with the project it was opened from.
    const [fresh, setFresh] = useState<string[] | null>(project ? [project] : null)
    const [freshReadOnly, setFreshReadOnly] = useState(false)

    const send = useMutation({
        mutationFn: async (
            asked:
                | { text: string; sources?: Source[]; repositories?: string[]; files?: File[] }
                | { retry: true }
                | { continue: true },
        ) => {
            const to =
                id ??
                (
                    await newSession({
                        projects: fresh ?? [],
                        readOnly: freshReadOnly,
                        ...(about && { item: about }),
                        ...(start && { start }),
                    })
                ).id
            const key = pilotKeys.session(workspace, to)
            try {
                // Files go into the chat first, so the question can name them.
                const { files, ...rest } = "text" in asked ? asked : { ...asked, files: undefined }
                const ids = []
                for (const file of files ?? []) ids.push(await addSessionFile(to, file))
                const model = chosen.choice && {
                    model: chosen.choice.model,
                    effort: chosen.choice.effort,
                }
                const body = {
                    ...rest,
                    ...model,
                    research,
                    ...(ai.data?.web ? { web } : {}),
                    ...(ids.length ? { files: ids } : {}),
                }
                const before = entries.filter((entry) => entry.role === "user").length
                await ask(
                    "/api/v1/pilot/sessions/" + to,
                    to,
                    body,
                    "text" in body ? before : before - 1,
                    async (interrupted) => {
                        await reloadChat(client, key, interrupted)
                        void client.invalidateQueries({ queryKey: chats })
                    },
                    research,
                    "continue" in asked ? entries.at(-1)?.parts : [],
                )
            } catch (problem) {
                // Nothing was asked, so the new chat has no use. The question's own problem is the one to show.
                if (!id) await removeSession(to).catch(() => {})
                throw problem
            }
            void client.invalidateQueries({ queryKey: chats })
            return to
        },
        onSuccess: (to) => {
            sent()
            if (!id) router.history.push(chatAddress(to))
        },
    })
    const change = useAction(
        { mutationFn: (body: ChangeSessionInput) => changeSession(id!, body) },
        [chatKey, chats],
    )
    const stop = useAction({ mutationFn: () => stopAnswer(id!) }, [chatKey])
    const wait = useAction(
        { mutationFn: (text: string) => waitSession(id!, text) },
        [chatKey],
        sent,
    )
    const compact = useAction({ mutationFn: () => compactSession(id!) }, [chatKey])
    const remove = useAction(
        {
            mutationFn: async () => {
                answer?.stop()
                await removeSession(id!)
            },
        },
        [chats],
        () => {
            router.history.push(pilotHere)
            client.removeQueries({ queryKey: chatKey })
        },
    )

    // The thread follows a new answer down unless the person scrolled up to read.
    const thread = useRef<HTMLDivElement>(null)
    const following = useRef(true)
    useLayoutEffect(() => {
        if (following.current && thread.current)
            thread.current.scrollTop = thread.current.scrollHeight
    }, [entries.length, answer, chat.isPending])

    // The answer is written without this page, for example after it was closed and opened again.
    const working = !!chat.data?.working && !answer
    useFinishedAway(!!answer || working)
    const latest = entries.at(-1)
    // kam says how the session's last answer ended; the page shows it where the answer itself does not.
    const state = chat.data?.about.state
    const unfinished =
        !working &&
        !answer &&
        !!latest &&
        !latest.ending &&
        !waiting.length &&
        (state === "interrupted" || state === "failed")
            ? state
            : undefined
    // While an answer is written, everything after its question comes from the live answer.
    const questions = entries.flatMap((entry, i) => (entry.role === "user" ? [i] : []))
    const current = answer && questions[answer.before]

    return {
        workspace,
        place,
        ai,
        chat,
        answer,
        answering,
        projects,
        entries,
        waiting,
        wait,
        subs,
        visible: current === undefined ? entries : entries.slice(0, current + 1),
        /** The live answer's question, when the saved chat does not have it yet. */
        asking: current === undefined ? answer?.question : undefined,
        working,
        unfinished,
        item: id ? chat.data?.item : about,
        scope: id ? (chat.data?.everything ? null : (chat.data?.projects ?? null)) : fresh,
        readOnly: id ? !!chat.data?.readOnly : freshReadOnly,
        fresh,
        freshReadOnly,
        setFresh,
        setFreshReadOnly,
        setScope: (next: string[] | null) =>
            id ? change.mutate({ projects: next ?? [] }) : setFresh(next),
        setReadOnly: (next: boolean) =>
            id ? change.mutate({ readOnly: next }) : setFreshReadOnly(next),
        rename: (title: string) => change.mutate({ title }),
        archive: (archived: boolean) => change.mutate({ archived }),
        send,
        stop,
        remove,
        chosen,
        research,
        setResearch,
        web,
        setWeb,
        compact,
        problem:
            send.error ?? wait.error ?? change.error ?? stop.error ?? remove.error ?? compact.error,
        thread,
        follow: (node: HTMLElement) => {
            following.current = node.scrollHeight - node.scrollTop - node.clientHeight < 60
        },
        submit: (value: string, sources: Source[], files: File[] = []) => {
            if (!value.trim() || send.isPending || wait.isPending) return
            following.current = true
            // While Pilot answers here, a message waits for the next answer. Files go with a question only.
            if (answer || working) {
                if (id && !files.length) wait.mutate(value.trim())
                return
            }
            send.mutate({ text: value.trim(), sources, files })
        },
    }
}

export type PilotChat = ReturnType<typeof usePilotChat>

/** Tells the tab's icon when an answer finished while the person was in another tab. */
function useFinishedAway(busy: boolean) {
    const before = useRef(busy)
    useEffect(() => {
        if (before.current && !busy) pilotFinishedAway()
        before.current = busy
    }, [busy])
}
