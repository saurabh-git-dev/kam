import { IconButton, Input, toast } from "@kam/ui"
import { Check, ChevronRight, Link2, X } from "@kam/ui/icons"
import { useQuery } from "@tanstack/react-query"
import { useState } from "react"
import { listProjectsOptions } from "../../../../shared/api/hooks/projects"
import { Copied, useCopied } from "../../../../shared/components/Loading"
import { copy } from "../../../../shared/lib/copy"
import { useItemPanelLinks } from "../../hooks/useItemPanelLinks"
import { useNarrowPanel } from "../../hooks/useNarrowPanel"
import { KeyButton } from "../../KeyButton"
import { usePanel } from "./context"
import { HeaderActions } from "./HeaderActions"

/** The project, the parent and the item's key, then watching, more, the link and close. On a phone, More holds watching and the link. */
export function Header() {
    const { close, itemLink } = usePanel()
    const phone = useNarrowPanel()
    const [manual, setManual] = useState(false)
    const [copied, setCopied] = useCopied()
    async function copyLink() {
        try {
            await copy(itemLink)
            setManual(false)
            if (phone) toast({ title: "Link copied" })
            else setCopied()
        } catch {
            setManual(true)
        }
    }
    return (
        <>
            <header className="flex min-h-12 items-center gap-1 px-4 py-2 text-sm text-ink-faint max-md:px-2">
                <Crumbs />
                <span className="flex-1" />
                <HeaderActions phone={phone} copyLink={copyLink} />
                {!phone && (
                    <IconButton label="Copy item link" className="relative" onClick={copyLink}>
                        {copied ? <Check aria-hidden /> : <Link2 aria-hidden />}
                        <Copied show={copied} text="Link copied" />
                    </IconButton>
                )}
                <IconButton label="Close" onClick={close}>
                    <X />
                </IconButton>
            </header>
            {manual && (
                <Input
                    readOnly
                    autoFocus
                    aria-label="Item link"
                    value={itemLink}
                    className="mx-4 mb-2 w-auto"
                    onFocus={(event) => event.currentTarget.select()}
                />
            )}
        </>
    )
}

function Crumbs() {
    const { items, id, projectKey, workspace, openItem } = usePanel()
    const projects = useQuery(listProjectsOptions(workspace)).data
    const { parent } = useItemPanelLinks()
    const row = items.find((one) => one.id === id)
    const project = projects?.find((one) => one.key === projectKey)
    const parentKey = parent && (parent.projectKey ?? projectKey) + "-" + parent.number
    return (
        <nav aria-label="Where the item is" className="flex min-w-0 items-center gap-1.5">
            <span className="truncate">{project?.name ?? projectKey}</span>
            {parent && (
                <>
                    <ChevronRight size={14} aria-hidden className="flex-none" />
                    <button
                        type="button"
                        className="max-w-48 truncate rounded-sm hover:text-ink hover:underline"
                        title={parent.title}
                        onClick={() => openItem(parent.id)}
                    >
                        {parentKey} {parent.title}
                    </button>
                </>
            )}
            <ChevronRight size={14} aria-hidden className="flex-none" />
            {row ? (
                <KeyButton itemKey={projectKey + "-" + row.number} className="text-ink" />
            ) : (
                <span className="font-semibold text-ink">Work item</span>
            )}
        </nav>
    )
}
