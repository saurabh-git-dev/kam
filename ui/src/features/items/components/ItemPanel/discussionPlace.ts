import type { ItemPlace } from "@kam/api"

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

/** The line under a place's name: how many replies of a thread are kept, and whether it is archived. */
export function placeNotes(place: ItemPlace) {
    const parts = []
    if (place.messages > 1)
        parts.push(place.messages === 2 ? "1 reply" : place.messages - 1 + " replies")
    if (place.archived) parts.push("archived")
    return parts.join(" · ")
}
