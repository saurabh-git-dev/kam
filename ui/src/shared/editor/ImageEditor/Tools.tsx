import { Button } from "@kam/ui"
import { ArrowUpRight, Crop, PenTool, Square, Type } from "@kam/ui/icons"
import { colors, thicknesses, type Tool } from "./marks"

const tools = [
    { tool: "pen", name: "Pen", Icon: PenTool },
    { tool: "crop", name: "Crop", Icon: Crop },
    { tool: "rectangle", name: "Rectangle", Icon: Square },
    { tool: "arrow", name: "Arrow", Icon: ArrowUpRight },
    { tool: "text", name: "Text", Icon: Type },
] as const

export type Pen = { tool: Tool; color: string; thickness: number }

/** What the mouse does on the picture, and the colour and width of what it draws. */
export function Tools({ pen, setPen }: { pen: Pen; setPen: (next: Pen) => void }) {
    return (
        <div className="flex flex-wrap items-center gap-1" role="toolbar" aria-label="Tools">
            {tools.map(({ tool, name, Icon }) => (
                <Button
                    key={tool}
                    type="button"
                    size="icon-sm"
                    variant={pen.tool === tool ? "secondary" : "ghost"}
                    aria-pressed={pen.tool === tool}
                    title={name}
                    aria-label={name}
                    onClick={() => setPen({ ...pen, tool })}
                >
                    <Icon />
                </Button>
            ))}
            <span className="mx-1 h-5 border-l border-line" />
            {colors.map(({ name, value }) => (
                <button
                    key={value}
                    type="button"
                    className="size-5 rounded-full border border-line aria-pressed:shadow-[0_0_0_2px_var(--background),0_0_0_4px_var(--primary)]"
                    style={{ background: value }}
                    aria-pressed={pen.color === value}
                    title={name}
                    aria-label={name}
                    onClick={() => setPen({ ...pen, color: value })}
                />
            ))}
            <span className="mx-1 h-5 border-l border-line" />
            {thicknesses.map(({ name, value }) => (
                <Button
                    key={value}
                    type="button"
                    size="icon-sm"
                    variant={pen.thickness === value ? "secondary" : "ghost"}
                    aria-pressed={pen.thickness === value}
                    title={name}
                    aria-label={name}
                    onClick={() => setPen({ ...pen, thickness: value })}
                >
                    <span className="w-4 rounded-full bg-current" style={{ height: value / 1.5 }} />
                </Button>
            ))}
        </div>
    )
}
