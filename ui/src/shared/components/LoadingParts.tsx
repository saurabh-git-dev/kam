import { Skeleton } from "@kam/ui"

// Pieces the loading pages are drawn with.

export const bar = (width: string, className = "") => (
    <Skeleton className={"h-3.5 " + className} style={{ width }} />
)

/** Rows of a title over a fainter line, with a mark before it and something after it where the page has them. */
export function TwoLines({
    widths,
    line,
    row,
    lead,
    trail,
}: {
    widths: number[]
    line: (width: number) => string
    row: string
    lead?: string
    trail?: React.ReactNode
}) {
    return widths.map((width) => (
        <div key={width} className={"flex gap-3 border-line " + row}>
            {lead && <Skeleton className={"shrink-0 " + lead} />}
            <div className="grid flex-1 gap-2">
                {bar(width + "%")}
                {bar(line(width), "h-3 opacity-70")}
            </div>
            {trail}
        </div>
    ))
}
