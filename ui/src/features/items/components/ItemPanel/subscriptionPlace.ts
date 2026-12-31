type Place = { channel: string; member: boolean; thread: boolean }

function channelName(place: Place) {
    if (!place.member) return "a channel you are not in"
    return place.channel ? "# " + place.channel : "a channel"
}

/** How a place where an item's changes are posted is named in a sentence. Its channel has no name for someone who is not in it. */
export const placeInText = (place: Place) =>
    place.thread ? "a thread in " + channelName(place) : channelName(place)

/** The same, to begin a line with. */
export function placeName(place: Place) {
    const name = placeInText(place)
    return name[0].toUpperCase() + name.slice(1)
}

/** In how many places, as words. */
export const placeCount = (places: number) => (places === 1 ? "1 place" : places + " places")
