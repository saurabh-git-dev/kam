import { useState } from "react"
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import type { Editor } from "@tiptap/core"
import { newChat, pilotKeys, removeChat, showChatOptions } from "../../../shared/api/hooks/pilot"
import { markdown } from "../../../shared/editor/Markdown"
import { currentWorkspace } from "../../../shared/lib/batch"
import { placeIn, put, ready, textOf, write } from "../components/Writer/pageText"
import { ask, reloadChat, useAnswer, type Writing } from "../pilotAnswer"
import { usePointing, type Source } from "../usePointing"

export type WriterChat = ReturnType<typeof usePilotWriterChat>

/** The chat behind Pilot's window in a page: what was asked, the texts Pilot wrote, and putting one in the page. */
export function usePilotWriterChat(editor: Editor, title: string, page?: string) {
    const workspace = currentWorkspace()
    const client = useQueryClient()
    const [place] = useState(() => placeIn(editor))
    const [chat, setChat] = useState("")
    const saved = useQuery({ ...showChatOptions(workspace, chat), enabled: !!chat })
    const [wish, setWish] = useState("")
    const pointing = usePointing(wish, setWish)
    const answer = useAnswer(chat)
    // Every text Pilot wrote in this chat. The newest is shown unless an earlier one is chosen.
    const entries = saved.data?.messages ?? []
    const texts = entries.filter((entry) => entry.role === "assistant")
    const [chosen, setChosen] = useState<number>()
    const at = Math.min(chosen ?? texts.length - 1, texts.length - 1)
    const current = texts[at]
    // A text changed by hand: where it started and what it is now.
    const [edit, setEdit] = useState<{ from: string; text: string }>()
    // Writes a new text instead of changing the one shown.
    const [over, setOver] = useState(false)
    const shown = edit?.text ?? textOf(current?.parts ?? [])
    const changing = !!current && !over
    const start = useMutation({
        mutationFn: async ({
            text,
            look,
            sources,
        }: {
            text: string
            look: boolean
            sources?: Source[]
        }) => {
            let id = chat
            if (!id) {
                id = (await newChat({ projects: [], readOnly: true, ...(page && { page }) })).id
                setChat(id)
            }
            // Pilot knows its newest text. Any other one goes along.
            const other = edit ? edit.text !== edit.from : at !== texts.length - 1
            const writing: Writing = changing
                ? { title, again: true, look, ...(other && { selected: shown }) }
                : { title, ...place, look }
            const key = pilotKeys.chat(workspace, id)
            try {
                await ask(
                    "/api/v1/ai/chats/" + id,
                    id,
                    { text, writing, sources },
                    0,
                    async (interrupted) => {
                        await reloadChat(client, key, interrupted)
                        void client.invalidateQueries({ queryKey: pilotKeys.chats(workspace) })
                    },
                )
            } catch (problem) {
                // Nothing was asked, so a new chat has no use. Removing it may fail too; the question's error matters.
                if (!chat) {
                    await removeChat(id).catch(() => {})
                    setChat("")
                }
                throw problem
            }
        },
        onSuccess: () => {
            setWish("")
            setChosen(undefined)
            setEdit(undefined)
            setOver(false)
        },
    })
    const insert = useMutation({
        mutationFn: async ({ below, close }: { below: boolean; close: () => void }) => {
            const content = await ready(shown)
            const { from, to } = editor.state.selection
            if (!below && place.selected !== (from === to ? "" : write(editor, from, to)))
                throw Error(
                    "Someone changed this text meanwhile. Insert the new text below it instead.",
                )
            put(editor, content, below)
            close()
        },
    })
    const startEdit = useMutation({
        mutationFn: async () => {
            // As the page will have it, with links to work items and pages.
            const text = markdown.serialize({ type: "doc", content: await ready(shown) }).trim()
            setEdit({ from: text, text })
        },
    })
    const busy = start.isPending || !!answer
    const parts = answer?.parts ?? (start.isPending ? [] : (current?.parts ?? []))
    return {
        place,
        chat,
        saved,
        wish,
        setWish,
        pointing,
        answer,
        texts,
        at,
        current,
        edit,
        over,
        shown,
        changing,
        start,
        insert,
        startEdit,
        busy,
        steps: parts.flatMap((part) => (part.step ? [part.step] : [])),
        /** What is shown: the text being written, or the chosen one. */
        text: answer || start.isPending ? textOf(parts) : shown,
        firstQuestion: entries.find((entry) => entry.role === "user")?.parts[0]?.text ?? "",
        problem: start.error ?? insert.error ?? startEdit.error,
        open: (id: string) => {
            setChat(id)
            setChosen(undefined)
        },
        choose: setChosen,
        setEdit,
        setOver,
        send: () => {
            if (!wish.trim() || busy) return
            start.mutate({ text: wish.trim(), look: true, sources: pointing.sources })
        },
    }
}
