import { Button, cn } from "@kam/ui"
import { Check, Link2, X } from "@kam/ui/icons"
import { useState } from "react"
import { Copied, useCopied } from "../../../../shared/components/Loading"
import { copy } from "../../../../shared/lib/copy"
import { KeyButton } from "../../KeyButton"
import { usePanel } from "./context"
import { HeaderActions } from "./HeaderActions"

const bar = cn(
    "flex min-h-11.5 items-center gap-1 border-b-0 px-3.75 py-2 text-muted-foreground **:data-[size=icon-sm]:flex-none max-[620px]:flex-wrap max-[620px]:gap-x-px max-[620px]:gap-y-0 max-[620px]:p-1.5 max-[620px]:**:data-[size=icon-sm]:size-10 max-[359px]:**:data-[size=icon-sm]:w-8.5 max-[359px]:**:data-[size=icon-sm]:min-w-0 [&_.item-number]:mr-1.5 [&_.item-number]:font-[550] [&_.item-number]:whitespace-nowrap [&_.item-number]:text-(--link) max-[620px]:[&_.item-number]:mr-auto max-[620px]:[&_.item-number]:ml-2",
)
export function Header() {
    const { items, id, projectKey, close, itemLink } = usePanel()
    const [manual, setManual] = useState(false)
    const [copied, setCopied] = useCopied()
    const linkItem = items.find((row) => row.id === id)
    async function copyLink() {
        try {
            await copy(itemLink)
            setManual(false)
            setCopied()
        } catch {
            setManual(true)
        }
    }
    return (
        <>
            <header className={bar}>
                <Button
                    variant="ghost"
                    size="icon-sm"
                    aria-label="Copy item link"
                    title="Copy item link"
                    onClick={copyLink}
                >
                    {copied ? <Check size={15} aria-hidden /> : <Link2 size={15} aria-hidden />}
                    <Copied show={copied} text="Link copied" />
                </Button>
                {linkItem ? (
                    <KeyButton
                        itemKey={projectKey + "-" + linkItem.number}
                        className="max-[620px]:mr-auto max-[620px]:ml-2"
                    />
                ) : (
                    <span className="item-number">Work item</span>
                )}
                <span className="flex-1" />
                <HeaderActions />
                <Button variant="ghost" size="icon-sm" aria-label="Close" onClick={close}>
                    <X size={18} />
                </Button>
            </header>
            {manual && (
                <label>
                    Item link
                    <input
                        readOnly
                        autoFocus
                        value={itemLink}
                        onFocus={(event) => event.currentTarget.select()}
                    />
                </label>
            )}
        </>
    )
}
