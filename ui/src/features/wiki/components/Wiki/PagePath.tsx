import { BookOpen, ChevronRight } from "@kam/ui/icons"
import { AppLink } from "../../../../shared/components/AppLink"
import type { Entry } from "../../hooks/useWiki"

export function PagePath({ trail, adding }: { trail: Entry[]; adding: boolean }) {
    return (
        <nav
            aria-label="Page path"
            className="mb-4 flex flex-wrap items-center gap-1 text-xs text-ink-faint"
        >
            <BookOpen size={14} /> Wiki
            {trail.map((entry) => (
                <span className="flex min-w-0 items-center gap-1" key={entry.id}>
                    <ChevronRight size={13} />
                    <AppLink href={"?page=" + entry.id} className="truncate hover:underline">
                        {entry.title}
                    </AppLink>
                </span>
            ))}
            {adding && (
                <>
                    <ChevronRight size={13} />
                    New page
                </>
            )}
        </nav>
    )
}

export function trailTo(id: string | undefined, byId: Map<string, Entry>) {
    const trail: Entry[] = []
    let cursor = byId.get(id ?? "")
    while (cursor) {
        trail.unshift(cursor)
        cursor = byId.get(cursor.parentId ?? "")
    }
    return trail
}
