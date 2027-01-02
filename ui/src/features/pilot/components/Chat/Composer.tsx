import { useEffect } from "react"
import { ArrowUp, Brain, Square } from "@kam/ui/icons"
import { AppLink } from "../../../../shared/components/AppLink"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { ItemKeyLink } from "../../../../shared/editor/ItemReferences"
import type { PilotChat } from "../../hooks/usePilotChat"
import type { PilotComposer } from "../../hooks/usePilotComposer"
import { TipButton } from "../../TipButton"
import { NoWebNote, switchedOn, WebButton } from "./ChatWeb"
import { AttachButton, PickedFiles } from "./ComposerFiles"
import { CompactOffer, ContextMeter } from "./ContextMeter"
import { ModelPicker } from "./ModelPicker"
import { Scope } from "./Scope"
import { columnClass } from "./Thread"

/** How full the chat is for the picked model: past where that model summarises a chat, or over its window. */
export function fill(chat: PilotChat) {
    const used = chat.chat.data?.contextTokens ?? 0
    const window = chat.chosen.model?.contextWindow
    const compactAt = chat.chosen.model?.compactAt ?? 0
    return {
        used,
        window,
        compactAt,
        near: compactAt > 0 && used >= compactAt,
        over: !!window && used > window,
    }
}

/** Research mode for the next message: Pilot looks further, for longer. The chat keeps the choice. */
function ResearchButton({ chat, disabled }: { chat: PilotChat; disabled: boolean }) {
    return (
        <TipButton
            label="Research"
            tip={
                chat.research
                    ? "Research is on: Pilot looks further, for up to 15 minutes"
                    : "Research: let Pilot look further before it answers"
            }
            aria-pressed={chat.research}
            className={switchedOn}
            disabled={disabled}
            onClick={() => chat.setResearch(!chat.research)}
        >
            <Brain />
        </TipButton>
    )
}

function SendButton({ chat, text, files }: { chat: PilotChat; text: string; files: number }) {
    const { answer, stop } = chat
    if (answer || chat.working)
        return (
            <>
                <TipButton
                    label="Stop"
                    variant={text.trim() ? "outline" : "default"}
                    className="rounded-[10px]"
                    disabled={answer ? answer.stopping : stop.isPending}
                    onClick={answer ? answer.stop : () => stop.mutate()}
                >
                    <Square className="size-3.25" fill="currentColor" />
                </TipButton>
                {!!text.trim() && (
                    <TipButton
                        label="Send"
                        tip={
                            files
                                ? "Files can be sent once Pilot has answered"
                                : "Send: Pilot reads it after this answer"
                        }
                        type="submit"
                        variant="default"
                        className="rounded-[10px]"
                        disabled={!!files || chat.wait.isPending || !chat.place.id}
                    >
                        <ArrowUp />
                    </TipButton>
                )}
            </>
        )
    // Research may run next to one other answer.
    const waiting = chat.answering && !chat.research
    return (
        <TipButton
            label="Send"
            tip={waiting ? "Pilot is still answering in another chat" : "Send"}
            type="submit"
            variant="default"
            className="rounded-[10px]"
            disabled={
                !text.trim() ||
                chat.send.isPending ||
                waiting ||
                !chat.ai.data?.enabled ||
                !chat.chosen.choice ||
                fill(chat).over
            }
        >
            <ArrowUp />
        </TipButton>
    )
}

export function Composer({ chat, composer }: { chat: PilotChat; composer: PilotComposer }) {
    const { text, type, pointing } = composer
    const { box } = pointing
    const enabled = !!chat.ai.data?.enabled
    const page = chat.place.id && chat.chat.data?.page
    const submit = () => chat.submit(text, pointing.sources, composer.files)
    useEffect(() => {
        if (window.innerWidth >= 768) box.current?.focus()
    }, [box, chat.ai.isPending])
    return (
        <form
            className={columnClass + " shrink-0 pt-0 pb-3 max-md:pt-0"}
            onSubmit={(event) => {
                event.preventDefault()
                submit()
            }}
        >
            <ErrorText error={chat.problem} />
            {chat.place.id && (fill(chat).over || (chat.chosen.changed && fill(chat).near)) && (
                <CompactOffer
                    over={fill(chat).over}
                    busy={chat.compact.isPending}
                    onCompact={() => chat.compact.mutate()}
                />
            )}
            <div className="relative mb-1.5 rounded-[14px] border border-line-strong bg-panel p-2 focus-within:border-primary">
                {pointing.list && (
                    <div className="absolute inset-x-0 bottom-full z-10 mb-2">{pointing.list}</div>
                )}
                <NoWebNote chat={chat} />
                <PickedFiles composer={composer} />
                <textarea
                    ref={box}
                    aria-label="Message to Pilot"
                    placeholder={
                        chat.item
                            ? "Ask about " + chat.item + "… # for an item or page, @ for a person"
                            : "Ask about work items, projects or the wiki… # for an item or page, @ for a person"
                    }
                    rows={2}
                    maxLength={10000}
                    value={text}
                    disabled={!enabled}
                    className="m-0 block field-sizing-content max-h-[40dvh] min-h-13 w-full resize-none overflow-auto border-0 bg-transparent px-1.75 py-1.25 text-sm/normal shadow-none outline-none focus-visible:shadow-none focus-visible:outline-none max-md:text-base"
                    {...pointing.aria}
                    onChange={(event) => {
                        type(event.target.value)
                        pointing.look(event.target)
                    }}
                    onClick={(event) => pointing.look(event.currentTarget)}
                    onPaste={(event) => {
                        const pasted = [...event.clipboardData.files]
                        if (!pasted.length) return
                        event.preventDefault()
                        composer.add(pasted)
                    }}
                    onKeyDown={(event) => {
                        if (pointing.key(event)) return
                        if (
                            event.key !== "Enter" ||
                            event.shiftKey ||
                            event.nativeEvent.isComposing
                        )
                            return
                        event.preventDefault()
                        submit()
                    }}
                />
                <div className="flex flex-wrap items-center gap-x-2 gap-y-1">
                    <Scope
                        value={chat.scope}
                        projects={chat.projects}
                        readOnly={chat.readOnly}
                        setReadOnly={chat.setReadOnly}
                        change={chat.setScope}
                    />
                    <AttachButton composer={composer} disabled={!enabled} />
                    <ResearchButton chat={chat} disabled={!enabled} />
                    <WebButton chat={chat} disabled={!enabled} />
                    {chat.item && (
                        <span className="text-[13px] text-ink-faint">
                            About <ItemKeyLink label={chat.item} />
                        </span>
                    )}
                    {page && (
                        <span className="truncate text-[13px] text-ink-faint">
                            For <AppLink href={"/wiki?page=" + page.id}>{page.title}</AppLink>
                        </span>
                    )}
                    <span className="ml-auto flex min-w-0 items-center gap-1">
                        <ContextMeter
                            used={fill(chat).used}
                            estimated={!!chat.chat.data?.contextEstimated}
                            window={fill(chat).window}
                            compactAt={fill(chat).compactAt}
                        />
                        <ModelPicker
                            models={chat.ai.data?.models ?? []}
                            chosen={chat.chosen}
                            disabled={!enabled}
                        />
                        <SendButton chat={chat} text={text} files={composer.files.length} />
                    </span>
                </div>
            </div>
            <small className="block text-center text-ink-faint">
                Pilot can make mistakes. Check important details.
            </small>
        </form>
    )
}
