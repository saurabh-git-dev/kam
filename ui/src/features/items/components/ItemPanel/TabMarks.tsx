import type { Mark } from "../../../../shared/components/PlatformMarks"

/** How many marks a tab shows before it only counts the rest. */
const most = 3

/** The marks of the services behind a tab, one over the edge of the next when there are several. */
export function TabMarks({ marks }: { marks: Mark[] }) {
    return (
        <span className="inline-flex flex-none items-center" aria-hidden>
            {marks.slice(0, most).map((Shown, i) => (
                <span
                    key={i}
                    className="grid size-4.5 place-items-center rounded-full bg-card not-first:-ml-1.5 not-first:shadow-[0_0_0_1.5px_var(--card)]"
                >
                    <Shown size={14} />
                </span>
            ))}
            {marks.length > most && (
                <span className="ml-0.5 text-[11px]">+{marks.length - most}</span>
            )}
        </span>
    )
}
