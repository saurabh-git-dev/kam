import type { ImgHTMLAttributes } from "react"
import { useLogo } from "../lib/logo"

/** The mark of this workspace: its logo, or the product's when it has none. The tab, the installed app and the
 * server's own pages show the same icon. */
export function AppMark({
    size = 16,
    ...props
}: { size?: number } & ImgHTMLAttributes<HTMLImageElement>) {
    const logo = useLogo()
    return <img src={logo} width={size} height={size} alt="" draggable={false} {...props} />
}
