import { cn } from "@kam/ui"
import { useQuery } from "@tanstack/react-query"
import { sessionStatusOptions } from "../../shared/api/hooks/pilot"
import { useWorking } from "./pilotAnswer"

/** Pulses while Pilot works, and stays still for an answer the person has not seen. */
export function AnswerDot({ working, className }: { working: boolean; className?: string }) {
    return (
        <span
            role="img"
            aria-label={working ? "Working" : "New answer"}
            className={cn(
                "size-2 shrink-0 rounded-full bg-primary",
                working && "animate-pulse animation-duration-[2.5s] motion-reduce:animate-none",
                className,
            )}
        />
    )
}

/** One dot for all of the person's chats, on every page. */
export function PilotDot({ workspace, className }: { workspace: string; className?: string }) {
    const status = useQuery({
        ...sessionStatusOptions(workspace),
        refetchInterval: (query) => (query.state.data?.working ? 3000 : false),
    })
    const working = useWorking() || !!status.data?.working
    if (!working && !status.data?.unread) return null
    return <AnswerDot working={working} className={className} />
}
