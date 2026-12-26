import { useEffect } from "react"
import { useQueryClient } from "@tanstack/react-query"
import { reminderKeys } from "../api/hooks/reminders"

/**
 * Keeps what the person read the same on every screen they have open: when they open an item or read something in
 * another tab, browser or device, the inbox, open boards and open items here follow at once. A new run of one of their
 * reminders comes the same way.
 */
export function useReadSync(workspace: string) {
    const client = useQueryClient()
    useEffect(() => {
        let stream: EventSource | undefined
        let timer = 0
        const refresh = () => {
            void client.invalidateQueries({ queryKey: ["inbox", workspace] })
            void client.invalidateQueries({ queryKey: ["unread-changes", workspace] })
            void client.invalidateQueries({ queryKey: reminderKeys.inbox(workspace) })
        }
        const open = () => {
            stream = new EventSource("/api/v1/notifications/read/events")
            stream.addEventListener("read", refresh)
            stream.addEventListener("error", () => {
                if (stream?.readyState !== EventSource.CLOSED) return
                // The server said no, for example after signing out. Try again a while later.
                timer = window.setTimeout(open, 30_000)
            })
        }
        // A hidden tab needs nothing: it catches up once it is back.
        const visibility = () => {
            if (document.visibilityState === "hidden") {
                stream?.close()
                stream = undefined
                window.clearTimeout(timer)
            } else if (!stream) {
                refresh()
                open()
            }
        }
        if (document.visibilityState === "visible") open()
        document.addEventListener("visibilitychange", visibility)
        return () => {
            document.removeEventListener("visibilitychange", visibility)
            window.clearTimeout(timer)
            stream?.close()
        }
    }, [client, workspace])
}
