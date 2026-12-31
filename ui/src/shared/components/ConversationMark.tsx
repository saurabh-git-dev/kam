import { conversationService } from "../../providers/registry"

/**
 * The mark of the chat service that a channel is in, beside the channel's name: channels can come from more than one
 * service. It is named after the service once, whatever the mark names itself. Nothing shows for a service this kam
 * does not have.
 */
export function ConversationMark({ source, size = 15 }: { source?: string; size?: number }) {
    const service = conversationService(source)
    if (!service) return null
    return (
        <span role="img" aria-label={service.name} className="inline-flex shrink-0">
            <span aria-hidden className="inline-flex">
                <service.Mark size={size} />
            </span>
        </span>
    )
}
