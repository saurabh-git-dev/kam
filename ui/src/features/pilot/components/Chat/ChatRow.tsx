import type { SessionRow as Row } from "@kam/api"
import { cn, sidePanelLink } from "@kam/ui"
import { AppLink } from "../../../../shared/components/AppLink"
import { DateText } from "../../../../shared/components/DateText"
import { agoText, dayOf, today } from "../../../../shared/lib/dates"
import { chatTitle } from "../../chatTitle"
import { useAnswer } from "../../pilotAnswer"
import { AnswerDot } from "../../PilotDot"
import { SubState } from "../Subs/SubState"
import { needsAttention, states, worst } from "../Subs/states"
import { chatAddress } from "../../../../shared/lib/chatAddress"

/** One chat, session or sub session in the list. */
export function ChatRow({
    chat,
    subs = [],
    open,
    places,
    close,
}: {
    chat: Row
    /** Its sub sessions, when it is listed with them. */
    subs?: Row[]
    /** It is the chat on screen. */
    open: boolean
    /** The list is of other places' sessions, so each row says where it was asked. */
    places: boolean
    close: () => void
}) {
    const sub = !!chat.parentId
    const under = [
        sub ? chat.kind === "collector" && "Collector" : places && chat.place,
        !sub && places && chat.placeName,
        sub && agoText(chat.usedAt),
    ].filter(Boolean)
    return (
        <AppLink
            className={cn(
                sidePanelLink,
                subs.length > 0 && "pr-8",
                // A row with a second line grows to hold it, instead of touching the next title.
                under.length > 0 && "h-auto min-h-ctl-sm py-1",
            )}
            href={chatAddress(chat.id)}
            aria-current={open ? "page" : undefined}
            title={chatTitle(chat.title)}
            onClick={close}
        >
            {sub && <SubState state={chat.state} size={13} />}
            <span className="grow truncate">
                {chatTitle(chat.title)}
                {under.length > 0 && (
                    <small className="block truncate text-ink-faint">{under.join(" · ")}</small>
                )}
            </span>
            {!sub && (
                <DateText
                    at={chat.usedAt}
                    form={dayOf(chat.usedAt) === today() ? "time" : "day"}
                    className="shrink-0 text-xs text-ink-faint tabular-nums"
                />
            )}
            {subs.length > 0 && <SubCount subs={subs} />}
            {!sub && <ChatMark chat={chat} open={open} />}
        </AppLink>
    )
}

/** How many sub sessions a session has, with the worst state among them. Nothing more when all are done. */
function SubCount({ subs }: { subs: Row[] }) {
    const state = worst(subs.map((sub) => sub.state))
    return (
        <span
            className="flex shrink-0 items-center gap-1 text-xs text-ink-faint tabular-nums"
            aria-label={
                subs.length +
                (subs.length === 1 ? " sub session" : " sub sessions") +
                (state ? ", " + states[state].label.toLowerCase() : "")
            }
        >
            {state && <SubState state={state} size={12} />}
            {subs.length}
        </span>
    )
}

/** What a session's own row shows at its end: that Pilot works, how it ended when that was badly, or a new answer. */
function ChatMark({ chat, open }: { chat: Row; open: boolean }) {
    const working = !!useAnswer(chat.id) || chat.working
    if (working) return <AnswerDot working />
    if (needsAttention(chat.state)) return <SubState state={chat.state} size={13} />
    // An open chat shows its answer itself.
    if (!chat.unread || open) return null
    return <AnswerDot working={false} />
}
