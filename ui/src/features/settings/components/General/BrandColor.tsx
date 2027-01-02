import {
    Button,
    ColorSwatches,
    IconButton,
    Input,
    Popover,
    PopoverContent,
    PopoverTrigger,
} from "@kam/ui"
import { TriangleAlert } from "@kam/ui/icons"
import { useQuery } from "@tanstack/react-query"
import { useState } from "react"
import {
    featureKeys,
    featuresOptions,
    setBrandColorOptions,
} from "../../../../shared/api/hooks/features"
import { useAction } from "../../../../shared/api/useAction"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { brandPalette, darkPage, type BrandClash } from "../../../../shared/lib/brand"
import { colors } from "../../../projects/components/Workflow/words"
import { productName } from "../../../../shared/lib/product"

const clashWords: Record<BrandClash, string> = {
    bad: "It is close to red, so buttons may look like an error.",
    warn: "It is close to amber, so buttons may look like a warning.",
    ok: "It is close to green, so buttons may look like done.",
}

/** The workspace's brand colour, which gives everyone's accent, with how it looks in both themes. */
export function BrandColor() {
    const features = useQuery(featuresOptions())
    const stored = features.data?.brandColor ?? ""
    const [typed, setTyped] = useState<string>()
    const color = (typed ?? stored).trim().toLowerCase()
    const palette = color ? brandPalette(color) : null
    const save = useAction(setBrandColorOptions(), [featureKeys.features], () =>
        setTyped(undefined),
    )
    return (
        <section aria-label="Brand colour" className="mt-8 grid max-w-xl gap-3">
            <div>
                <h3 className="font-semibold">Brand colour</h3>
                <p className="text-ink-faint">
                    The accent everyone sees on buttons, links and focus. {productName}'s own marks
                    keep their blue.
                </p>
            </div>
            <p className="text-ink-faint">
                {stored ? "Now " + stored + "." : `Now ${productName}'s own blue.`}
            </p>
            <form
                className="flex flex-wrap items-center gap-2"
                onSubmit={(event) => {
                    event.preventDefault()
                    save.mutate(color)
                }}
            >
                <Popover>
                    <PopoverTrigger
                        render={
                            <IconButton
                                type="button"
                                variant="secondary"
                                size="md"
                                label="Pick a brand colour"
                            />
                        }
                    >
                        <Swatch color={palette ? color : undefined} />
                    </PopoverTrigger>
                    <PopoverContent align="start" className="w-auto">
                        <ColorSwatches colors={colors} value={color} custom onChange={setTyped} />
                    </PopoverContent>
                </Popover>
                <Input
                    aria-label="Brand colour as #rrggbb"
                    className="mt-0 w-32"
                    placeholder="#rrggbb"
                    maxLength={7}
                    value={typed ?? stored}
                    onChange={(event) => setTyped(event.target.value)}
                />
                <Button
                    type="submit"
                    variant="outline"
                    disabled={save.isPending || color === stored || (!!color && !palette)}
                >
                    Save colour
                </Button>
                {stored && (
                    <Button
                        type="button"
                        variant="ghost"
                        disabled={save.isPending}
                        onClick={() => save.mutate("")}
                    >
                        Use {productName}'s blue
                    </Button>
                )}
            </form>
            {color && !palette && <p className="text-bad">Write the colour as #rrggbb.</p>}
            {palette && (
                <div className="grid gap-2 sm:grid-cols-2" aria-label="Preview">
                    <Preview
                        name="Light"
                        page="white"
                        accent={palette.light}
                        ink={palette.lightInk}
                    />
                    <Preview
                        name="Dark"
                        page={darkPage}
                        accent={palette.dark}
                        ink={palette.darkInk}
                    />
                </div>
            )}
            {palette?.clashes.map((clash) => (
                <p key={clash} className="flex items-center gap-2 text-warn">
                    <TriangleAlert size={14} aria-hidden />
                    {clashWords[clash]}
                </p>
            ))}
            <ErrorText error={features.error ?? save.error} />
        </section>
    )
}

// The colours come from the brand colour itself, so they are set inline rather than as tokens.
function Swatch({ color }: { color?: string }) {
    return (
        <span
            aria-hidden
            className="size-4 rounded-full border border-line-strong bg-primary"
            style={color ? { background: color } : undefined}
        />
    )
}

function Preview({
    name,
    page,
    accent,
    ink,
}: {
    name: string
    page: string
    accent: string
    ink: string
}) {
    return (
        <div className="flex items-center gap-3 rounded-lg border p-3" style={{ background: page }}>
            <span
                className="rounded-md px-3 py-1.5 text-sm font-medium"
                style={{ background: accent, color: ink }}
            >
                {name} button
            </span>
            <span className="text-sm font-medium" style={{ color: accent }}>
                Link
            </span>
        </div>
    )
}
