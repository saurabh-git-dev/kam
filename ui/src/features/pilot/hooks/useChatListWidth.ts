import { useState } from "react"

// The width of the list of chats, as the person dragged it, kept by this browser: a screen's own layout.
const key = "kam.pilot.chat-list-width"
export const chatListWidths = { initial: 300, min: 220, max: 480 }

function stored() {
    try {
        const width = Number(localStorage.getItem(key))
        return width >= chatListWidths.min && width <= chatListWidths.max
            ? width
            : chatListWidths.initial
    } catch {
        return chatListWidths.initial
    }
}

export function useChatListWidth() {
    const [width, setWidth] = useState(stored)
    return {
        width,
        setWidth: (next: number) => {
            setWidth(next)
            try {
                localStorage.setItem(key, String(next))
            } catch {
                // Without storage the width holds until the page is left.
            }
        },
    }
}
