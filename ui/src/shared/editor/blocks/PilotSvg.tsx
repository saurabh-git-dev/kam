import { useMemo, type ReactNode } from "react"
import { safeSvg } from "../../files/safeSvg"
import { DrawnFrom } from "./PilotDiagram"

/** Whether a code block is an SVG picture. Models also mark one as XML or HTML. */
export const isSvgCode = (language: string | null | undefined, body: string) =>
    /^svg$/i.test(language?.trim() ?? "") ||
    (/^(xml|html)$/i.test(language?.trim() ?? "") && /^\s*(<\?xml[^>]*>\s*)?<svg[\s>]/i.test(body))

function draw(source: string) {
    // HTML needs no namespace, so models leave it out. The cleaner still decides what is kept.
    const bare = /^\s*<svg(?=[\s>])(?![^>]*\sxmlns\s*=)/.exec(source)?.[0]
    const text = bare
        ? bare + ' xmlns="http://www.w3.org/2000/svg"' + source.slice(bare.length)
        : source
    try {
        return safeSvg(text.trim())
    } catch {
        // Whatever the reason, the code shows with a note that it is not drawn.
        return
    }
}

/** An SVG picture that Pilot wrote: a cleaned copy in an <img>, where it is from, and its source. */
export function PilotSvg({ source, children }: { source: string; children: ReactNode }) {
    const picture = useMemo(() => draw(source), [source])
    return (
        <div data-text={source}>
            <div className="diagram">
                {picture ? (
                    <img src={picture} alt="SVG drawn from the answer" className="bg-white" />
                ) : (
                    children
                )}
                {!picture && (
                    <small role="status">
                        This SVG can’t be shown safely, so its text is shown.
                    </small>
                )}
            </div>
            {picture && <DrawnFrom source={source}>{children}</DrawnFrom>}
        </div>
    )
}
