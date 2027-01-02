import { MessageSquare } from "@kam/ui/icons"
import { useLayoutEffect, useRef, useState } from "react"
import { Markdown } from "../editor/Markdown"
import { AppLink } from "./AppLink"
import { chatAddress } from "../lib/chatAddress"

const action =
    "inline-flex items-center gap-1.5 text-xs font-medium text-primary-text hover:underline"

/** Markdown shown up to about 10 lines, with See more to open the rest in place, and a link to its Pilot chat. */
export function LongText({ text, chatId }: { text: string; chatId?: string | null }) {
    const box = useRef<HTMLDivElement>(null)
    const [open, setOpen] = useState(false)
    const [long, setLong] = useState(false)
    useLayoutEffect(() => {
        const el = box.current
        if (el && !open) setLong(el.scrollHeight > el.clientHeight + 1)
    }, [text, open])
    const clamped = long && !open
    return (
        <div>
            <div
                ref={box}
                className={
                    "text-sm " +
                    (open ? "" : "max-h-52 overflow-hidden ") +
                    (clamped ? "mask-b-from-70%" : "")
                }
            >
                <Markdown text={text} />
            </div>
            {(long || chatId) && (
                <div className="mt-1 flex items-center gap-4">
                    {long && (
                        <button type="button" className={action} onClick={() => setOpen(!open)}>
                            {open ? "See less" : "See more"}
                        </button>
                    )}
                    {chatId && (
                        <AppLink className={action} href={chatAddress(chatId)}>
                            <MessageSquare size={13} />
                            Open chat
                        </AppLink>
                    )}
                </div>
            )}
        </div>
    )
}
