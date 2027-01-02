// kam's mark, drawn in a square of 100. Its colours are tokens (--k-mark, --k-mark-dot in tokens.css); a picture of
// it that cannot read them, such as the tab's icon, is given their values.

export const markBody =
    "M58 16C30 19 20 27 15 53L9 87C7 96 17 101 24 95L41 81Q44 78 47 81L62 95C68 101 78 97 79 88Q83 56 90 33Z"
export const markTuft = "M62 15Q79 11 86 2Q94 13 91 29Z"
/** The centres of the two eyes; both lean 7 degrees. */
export const eyeCentres = [53, 70] as const
export const eyeY = 48

export type MarkFace = "open" | "sleep" | "happy"
export type MarkColours = { body: string; dot?: string }

/**
 * The flat mark as an SVG document, for the tab's icon and the app icons. `bold` is the cut for 16 px, whose eyes
 * would vanish at the drawn size; `dot` adds the red dot of something new.
 */
export function markSvg({
    colours,
    face = "open",
    bold = false,
    dot = false,
}: {
    colours: MarkColours
    face?: MarkFace
    bold?: boolean
    dot?: boolean
}) {
    const rx = bold ? 6.6 : 4.6
    const ry = bold ? 11 : 9
    const stroke = bold ? 6 : 3.6
    const curve = `fill="none" stroke="white" stroke-width="${stroke}" stroke-linecap="round"`
    const drawn = {
        open: eyeCentres
            .map(
                (x) =>
                    `<ellipse cx="${x}" cy="${eyeY}" rx="${rx}" ry="${ry}" transform="rotate(7 ${x} ${eyeY})" fill="white"/>`,
            )
            .join(""),
        sleep: `<path d="M47 48Q53.4 55 59 48M64 48Q70.4 55 76 48" ${curve}/>`,
        happy: `<path d="M47.5 51Q53.4 41 59 50.5M64.5 51Q70.4 41 76 50.5" ${curve}/>`,
    }[face]
    const mark =
        dot && colours.dot
            ? `<circle cx="84" cy="84" r="15" fill="${colours.dot}" stroke="white" stroke-width="5"/>`
            : ""
    return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 100 100"><path fill="${colours.body}" d="${markBody}${markTuft}"/>${drawn}${mark}</svg>`
}

export const markDataURL = (options: Parameters<typeof markSvg>[0]) =>
    "data:image/svg+xml," + encodeURIComponent(markSvg(options))
