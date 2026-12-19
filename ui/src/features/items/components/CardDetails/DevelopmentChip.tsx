import { ExternalLink } from "@kam/ui/icons"
import {
    HostMark,
    HostStack,
    kindIcons,
    stateTones,
    useHostCounts,
    type DevelopmentLink,
} from "../Development"
import { DetailChip, popupRow } from "./DetailChip"

/** How many issues and pull requests a card has, and each one in its popup. */
export function DevelopmentChip({ links }: { links: DevelopmentLink[] }) {
    const counts = useHostCounts(links)
    return (
        <DetailChip
            look="plain"
            label={"Development · " + counts.map((one) => one.count + " " + one.name).join(", ")}
            icon={<HostStack counts={counts} />}
            value={links.length}
        >
            <strong>Development</strong>
            {links.map((link) => {
                const Icon = kindIcons[link.kind]
                return (
                    <a
                        className={popupRow}
                        key={link.url}
                        href={link.url}
                        target="_blank"
                        rel="noreferrer"
                    >
                        <Icon size={15} className={stateTones[link.state]} />
                        <span>
                            <small>
                                <HostMark host={link.host} size={12} /> {link.repository}#
                                {Math.abs(link.number)} · {link.state}
                            </small>
                            {link.title}
                        </span>
                        <ExternalLink className="ml-auto" size={13} />
                    </a>
                )
            })}
        </DetailChip>
    )
}
