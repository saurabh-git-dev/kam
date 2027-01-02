import { Globe } from "@kam/ui/icons"
import type { PilotChat } from "../../hooks/usePilotChat"
import { TipButton } from "../../TipButton"
import { noteClass } from "./classes"

/** Whether the model picked for the next question can read the web. */
export const modelReadsWeb = (chat: PilotChat) => !!chat.chosen.model?.web.length

/** The web for this chat, offered only where the workspace allows it. The chat keeps the choice. */
/** How a switch of the composer, such as Research or Web, shows that it is on. */
export const switchedOn =
    "aria-pressed:bg-primary/15 aria-pressed:text-primary-text aria-pressed:hover:bg-primary/20"

export function WebButton({ chat, disabled }: { chat: PilotChat; disabled: boolean }) {
    if (!chat.ai.data?.web) return null
    return (
        <TipButton
            label="Web"
            tip={
                chat.web
                    ? "The web is on: Pilot may search and read websites in this chat"
                    : "Web: let Pilot search and read websites in this chat"
            }
            aria-pressed={chat.web}
            className={switchedOn}
            disabled={disabled}
            onClick={() => chat.setWeb(!chat.web)}
        >
            <Globe />
        </TipButton>
    )
}

/** Says so when the web is on but the picked model can't read it, which would otherwise go unnoticed. */
export function NoWebNote({ chat }: { chat: PilotChat }) {
    const model = chat.chosen.model
    if (!chat.web || !model || modelReadsWeb(chat)) return null
    return (
        <p role="status" className={noteClass + " px-1 pb-1.5"}>
            The web is on, but {model.name || model.model} can't read it. Pilot answers without the
            web, unless you pick a model that can.
        </p>
    )
}
