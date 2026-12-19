import { useState } from "react"
import { NativeSelect, NativeSelectOption } from "@kam/ui"
import { Lock, LockOpen } from "@kam/ui/icons"
import { largest, percentOf, resized, scaled, sizeOf, type Box, type Size } from "./geometry"

const field = "h-7 w-18 rounded-md border border-line bg-background px-1.5 text-[13px] tabular-nums"

/** The size the picture is saved at, in pixels or as a share of the crop. The ratio is kept unless unlocked. */
export function SizeFields({
    crop,
    size,
    resize,
}: {
    crop: Box
    size: Size
    resize: (size: Size) => void
}) {
    const [unit, setUnit] = useState<"px" | "%">("px")
    const [locked, setLocked] = useState(true)
    const base = sizeOf(crop)
    const ratio = locked ? crop.w / crop.h : undefined
    const shown = (side: "width" | "height") =>
        unit === "px" ? size[side] : percentOf(size[side], base[side])
    function set(side: "width" | "height", typed: string) {
        const value = Number(typed)
        if (!value || value < 1) return
        let next = resized(size, { [side]: value }, ratio)
        if (unit === "%") {
            const percent = scaled(base, value)
            next = locked ? percent : { ...size, [side]: percent[side] }
        }
        if (next.width !== size.width || next.height !== size.height) resize(next)
    }
    const input = (side: "width" | "height", label: string) => (
        <input
            type="number"
            className={field}
            aria-label={label}
            min={1}
            max={unit === "px" ? largest : 1000}
            // A new value from undo or a crop replaces what was typed.
            key={side + unit + shown(side)}
            defaultValue={shown(side)}
            onBlur={(event) => set(side, event.target.value)}
            onKeyDown={(event) => {
                if (event.key !== "Enter") return
                event.preventDefault()
                set(side, event.currentTarget.value)
            }}
        />
    )
    return (
        <div className="flex flex-wrap items-center gap-1.5 text-[13px]">
            {input("width", "Width")}
            <button
                type="button"
                className="rounded-sm p-1 text-muted-foreground hover:text-foreground"
                aria-pressed={locked}
                aria-label="Keep the ratio"
                title={locked ? "The ratio is kept" : "Width and height change apart"}
                onClick={() => setLocked(!locked)}
            >
                {locked ? <Lock size={14} /> : <LockOpen size={14} />}
            </button>
            {input("height", "Height")}
            <NativeSelect
                size="sm"
                aria-label="Unit"
                value={unit}
                onChange={(event) => setUnit(event.target.value as "px" | "%")}
            >
                <NativeSelectOption value="px">px</NativeSelectOption>
                <NativeSelectOption value="%">%</NativeSelectOption>
            </NativeSelect>
        </div>
    )
}
