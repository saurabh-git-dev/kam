import type { AppSetup } from "@kam/api"
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from "@kam/ui"
import { encode } from "uqr"

// Dark on white in every theme, because some apps cannot read it the other way round.
function QRCode({ text }: { text: string }) {
    const { data, size } = encode(text, { border: 2 })
    const path = data
        .flatMap((row, y) => row.map((dark, x) => (dark ? `M${x} ${y}h1v1h-1z` : "")))
        .join("")
    return (
        <svg
            className="w-47.5 rounded-[10px]"
            viewBox={`0 0 ${size} ${size}`}
            role="img"
            aria-label="QR code for your authenticator app"
            shapeRendering="crispEdges"
        >
            <rect width={size} height={size} fill="#fff" />
            <path d={path} fill="#000" />
        </svg>
    )
}

/** The code to scan with an authenticator app, and its key to type for those who can't scan. */
export function ScanCode({ secret }: { secret: AppSetup }) {
    return (
        <div className="grid justify-items-center gap-3">
            <QRCode text={secret.address} />
            <Collapsible className="w-full text-center">
                <CollapsibleTrigger className="text-sm text-muted hover:underline">
                    Can’t scan it?
                </CollapsibleTrigger>
                <CollapsibleContent>
                    <p className="mt-2 text-muted">Enter this key in your app:</p>
                    <code className="break-all select-all">
                        {secret.key.match(/.{1,4}/g)!.join(" ")}
                    </code>
                </CollapsibleContent>
            </Collapsible>
        </div>
    )
}
