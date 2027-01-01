import type { ItemPlace } from "@kam/api"
import { dayOnly } from "../../../../shared/lib/dates"

/** How a place is named in a row. Its channel has no name for someone who is not in it. */
export function placeTitle(place: ItemPlace) {
    if (!place.member) return "A channel you are not in"
    return place.channelName ? "# " + place.channelName : "A channel"
}

/** The same place in a sentence, such as a question before it is removed. */
export function placeWords(place: ItemPlace) {
    const channel = placeTitle(place).replace(/^A /, "a ")
    return place.kind === "thread" ? "a thread in " + channel : channel
}

/** What the place is, and who linked it: a channel, or a thread with its day and how many replies are kept. */
export function placeAbout(place: ItemPlace) {
    const parts = [place.kind === "thread" ? "Thread" : "Channel"]
    if (place.kind === "thread" && place.startedAt) parts[0] += " of " + dayOnly(place.startedAt)
    if (place.messages > 1)
        parts.push(place.messages === 2 ? "1 reply" : place.messages - 1 + " replies")
    if (place.linkedBy) parts.push("linked by " + place.linkedBy)
    if (place.archived) parts.push("archived")
    return parts.join(" · ")
}
