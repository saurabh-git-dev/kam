import { CodeBlock } from "./CodeBlock"
import { Diagram, isDiagram } from "./ShownDiagram"
import { PilotDiagram } from "./PilotDiagram"
import { isSvgCode, PilotSvg } from "./PilotSvg"

/** A code block in a text, or the picture that it describes. */
export function ShownCode({
    body,
    language,
    pilot,
    unfinished,
}: {
    body: string
    language?: string
    pilot: boolean
    /** Pilot is still writing it. */
    unfinished: boolean
}) {
    const code = <CodeBlock body={body} language={language} />
    if (unfinished) return code
    // Drawing what Pilot wrote is safe: the picture is an <img> in which nothing runs, links or loads. Pilot can
    // still be steered into a misleading picture, so its label says where it is from and its source is a click away.
    if (pilot && isSvgCode(language, body)) return <PilotSvg source={body}>{code}</PilotSvg>
    if (!isDiagram(language)) return code
    const Drawn = pilot ? PilotDiagram : Diagram
    return <Drawn source={body}>{code}</Drawn>
}
