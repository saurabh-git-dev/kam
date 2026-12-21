import { Button, cn } from "@kam/ui"
import { Check, Link2, Pencil, X } from "@kam/ui/icons"
import { useState } from "react"
import { Copied, useCopied } from "../../../../shared/components/Loading"
import { copy } from "../../../../shared/lib/copy"
import { useItemPanelEdit } from "../../hooks/useItemPanelEdit"
import { KeyButton } from "../../WorkUI"
import { usePanel } from "./context"
import { HeaderActions, type Layout } from "./HeaderActions"

// The bar at the top of the panel. On a phone the buttons stand above the title, so both have room; below 360 px they
// all stay on one line.
const bar = cn(
    "flex min-h-11.5 items-center gap-1 border-b-0 px-3.75 py-2 text-muted-foreground **:data-[size=icon-sm]:flex-none max-[620px]:flex-wrap max-[620px]:gap-x-px max-[620px]:gap-y-0 max-[620px]:p-1.5 max-[620px]:**:data-[size=icon-sm]:size-10 max-[359px]:**:data-[size=icon-sm]:w-8.5 max-[359px]:**:data-[size=icon-sm]:min-w-0 [&_.item-number]:mr-1.5 [&_.item-number]:font-[550] [&_.item-number]:whitespace-nowrap [&_.item-number]:text-(--link) max-[620px]:[&_.item-number]:mr-auto max-[620px]:[&_.item-number]:ml-2",
)
const titleBox = cn(
    "flex min-w-0 flex-1 items-center gap-1 border-l border-line pl-2.5 max-[620px]:order-1 max-[620px]:basis-full max-[620px]:items-start max-[620px]:border-l-0 max-[620px]:pl-2",
)
const heading = cn(
    "min-w-0 truncate text-[17px] font-[650] tracking-[-0.035em] text-foreground max-[620px]:max-h-[25dvh] max-[620px]:flex-1 max-[620px]:overflow-auto max-[620px]:py-1.5 max-[620px]:leading-[1.4] max-[620px]:wrap-anywhere max-[620px]:whitespace-normal",
)

/** The item's link to copy, its key and title, which can be renamed, and the buttons for the whole item. */
export function Header({ layout }: { layout: Layout }) {
    const { detail, items, id, projectKey, canEdit, busy, close, itemLink } = usePanel()
    const { update } = useItemPanelEdit()
    const [renaming, setRenaming] = useState(false)
    const [manual, setManual] = useState(false)
    const [copied, setCopied] = useCopied()
    const item = detail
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
                {!item && linkItem && (
                    <div className={titleBox}>
                        <h2 className={heading} title={linkItem.title}>
                            {linkItem.title}
                        </h2>
                    </div>
                )}
                {item && (
                    <div className={titleBox}>
                        {renaming ? (
                            <form
                                className="flex min-w-0 grow gap-2"
                                onSubmit={(e) => {
                                    e.preventDefault()
                                    const title = new FormData(e.currentTarget).get("title")
                                    update({ title: String(title).trim() }, () =>
                                        setRenaming(false),
                                    )
                                }}
                            >
                                <input
                                    required
                                    aria-label="Title"
                                    name="title"
                                    autoFocus
                                    defaultValue={item.title}
                                    maxLength={250}
                                    className="w-0 min-w-0 flex-1"
                                />
                                <Button type="submit" disabled={busy} size="sm">
                                    Save
                                </Button>
                                <Button
                                    variant="outline"
                                    size="sm"
                                    type="button"
                                    onClick={() => setRenaming(false)}
                                >
                                    Cancel
                                </Button>
                            </form>
                        ) : (
                            <>
                                <h2 id="item-heading" className={heading} title={item.title}>
                                    {item.title}
                                </h2>
                                {canEdit && (
                                    <Button
                                        variant="ghost"
                                        size="icon-sm"
                                        aria-label="Rename item"
                                        onClick={() => setRenaming(true)}
                                    >
                                        <Pencil size={15} />
                                    </Button>
                                )}
                            </>
                        )}
                    </div>
                )}
                {!renaming && <HeaderActions layout={layout} />}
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
