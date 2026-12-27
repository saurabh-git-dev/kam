import { cn } from "@kam/ui"

const tones = {
    live: cn("bg-emerald-500"),
    quiet: cn("bg-amber-500"),
    off: cn("bg-muted-foreground/40"),
}

// TabDot is a tab's name with a dot for whether it tells you now; the title says how.
export function TabDot({
    name,
    tone,
    title,
}: {
    name: string
    tone: keyof typeof tones
    title: string
}) {
    return (
        <span title={title} className="flex items-center gap-2">
            {name}
            <span aria-hidden className={"size-2 shrink-0 rounded-full " + tones[tone]} />
        </span>
    )
}
