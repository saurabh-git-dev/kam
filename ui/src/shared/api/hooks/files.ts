import { queryOptions } from "@tanstack/react-query"
import { maxSvg, safeSvg, UnsafeSvg } from "../../files/safeSvg"
import { refusal } from "../../lib/request"

/** The text of an SVG file and its picture, which can only draw. A file is never changed, so it is read once. */
export const svgFileOptions = (src: string, sizeBytes: number) =>
    queryOptions({
        queryKey: [src, "svg"],
        queryFn: async ({ signal }) => {
            if (sizeBytes > maxSvg) throw new UnsafeSvg("This picture is too large.")
            const response = await fetch(src, { signal })
            if (!response.ok) throw await refusal(response)
            const source = await response.text()
            return { source, picture: safeSvg(source) }
        },
        staleTime: Infinity,
        retry: false,
    })
