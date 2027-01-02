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
