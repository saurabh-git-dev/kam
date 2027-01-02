import { topBarPlace, topBarPlaces } from "./TopBarSlot"

/** The top bar's places, for a test that shows a page without the frame around it. */
export function addTopBarPlaces() {
    for (const place of topBarPlaces) {
        const slot = document.createElement("div")
        document.body.append(slot)
        topBarPlace[place](slot)
    }
}
