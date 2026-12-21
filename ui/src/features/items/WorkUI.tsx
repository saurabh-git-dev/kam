import { PriorityIcon, WorkflowIcon } from "@kam/ui/workflow"
import { Copied, useCopied } from "../../shared/components/Loading"
import { Check, Copy } from "@kam/ui/icons"
import type { State } from "./boardDisplay"
import { copy } from "../../shared/lib/copy"
import { CopyLink } from "../../shared/components/linked"
import { cn } from "@kam/ui"
export function Priority({ value, compact = false }: { value: string; compact?: boolean }) {
    const name = value === "none" ? "No priority" : value[0].toUpperCase() + value.slice(1)
    return (
        <span className="inline-flex items-center gap-1.5" title={name}>
            <PriorityIcon value={value} size={13} label={name} />
            {!compact && name}
        </span>
    )
}
/** The look of a chip: a status, a label or a value in the history. */
export const chipLook = cn(
    "inline-flex max-w-full items-center gap-1 rounded-md border border-line px-1.5 py-0.5 align-middle text-[11px] font-medium wrap-anywhere text-foreground [&_svg]:size-3",
)

export function Chip({ entry }: { entry: Pick<State, "color" | "icon" | "name"> }) {
    const color = entry.color || "#7893af"
    return (
        <span className={chipLook} style={{ borderColor: color + "55", background: color + "12" }}>
            <WorkflowIcon {...entry} />
            {entry.name}
        </span>
    )
}
/** The link icon copies the address of an item, and its key copies only the key. */
export function CopyKey({ itemKey }: { itemKey: string }) {
    const [copied, setCopied] = useCopied()
    return (
        <span className="inline-flex items-center gap-1">
            <span className="-my-1.5 -ml-1.5 inline-flex text-muted">
                <CopyLink
                    label={"Copy link to " + itemKey}
                    title="Copy link"
                    link={() => location.origin + location.pathname + "?item=" + itemKey}
                />
            </span>
            <button
                type="button"
                className="group -mx-1.25 -my-0.75 inline-flex items-center gap-1.25 rounded-[5px] px-1.25 py-0.75 hover:bg-soft hover:text-foreground [&>svg]:opacity-0 [&>svg]:group-hover:opacity-100 [&>svg]:group-focus-visible:opacity-100 [&>svg]:group-has-[[role=status]:not(:empty)]:opacity-100"
                title="Copy ID"
                aria-label={"Copy ID " + itemKey}
                onClick={async () => {
                    try {
                        await copy(itemKey)
                        setCopied()
                    } catch {
                        window.prompt("Copy this ID", itemKey)
                    }
                }}
            >
                {itemKey}
                {copied ? <Check size={12} aria-hidden /> : <Copy size={12} aria-hidden />}
                <Copied show={copied} text="ID copied" />
            </button>
        </span>
    )
}

/** The key at the top of an open item. A click copies it. */
export function KeyButton({ itemKey, className }: { itemKey: string; className?: string }) {
    const [copied, setCopied] = useCopied()
    return (
        <button
            type="button"
            className={cn(
                "relative cursor-copy rounded-sm px-0.5 font-[550] hover:bg-(--link)/10",
                className,
            )}
            title={"Copy " + itemKey}
            aria-label={"Copy " + itemKey}
            onClick={async () => {
                try {
                    await copy(itemKey)
                    setCopied()
                } catch {
                    window.prompt("Copy this ID", itemKey)
                }
            }}
        >
            {itemKey}
            <Copied show={copied} text={"Copied " + itemKey} />
        </button>
    )
}
