import { useState, type ReactNode } from "react"
import { Badge, Collapsible, CollapsibleContent, CollapsibleTrigger } from "@kam/ui"
import { ChevronRight } from "@kam/ui/icons"
import { SwitchRow } from "../Kit/Inputs"

type BotRight = { name: string; about: string; on: boolean; change?: (on: boolean) => void }

export function BotRow(props: {
    logo: ReactNode
    name: string
    tag: string
    about: string
    state?: string
    rights: BotRight[]
    more?: ReactNode
}) {
    const key = "kam.bot-open." + props.name
    const [open, setOpen] = useState(() => sessionStorage.getItem(key) === "1")
    const toggle = (now: boolean) => {
        setOpen(now)
        if (now) sessionStorage.setItem(key, "1")
        else sessionStorage.removeItem(key)
    }
    return (
        <li>
            <Collapsible open={open} onOpenChange={toggle}>
                <CollapsibleTrigger className="group flex w-full min-w-0 items-center gap-3.5 px-4 py-2.75 text-left hover:bg-hover">
                    <span className="flex size-8 shrink-0 items-center justify-center rounded-md bg-hover">
                        {props.logo}
                    </span>
                    <span className="min-w-0 flex-1">
                        <strong className="flex items-center gap-2 font-medium">
                            {props.name}
                            <Badge variant="outline">{props.tag}</Badge>
                        </strong>
                        <small className="block text-xs text-ink-faint">{props.about}</small>
                    </span>
                    {props.state && (
                        <Badge variant={props.state === "On" ? "secondary" : "outline"}>
                            {props.state}
                        </Badge>
                    )}
                    <ChevronRight
                        size={16}
                        aria-hidden
                        className="shrink-0 text-ink-faint transition-transform group-aria-expanded:rotate-90"
                    />
                </CollapsibleTrigger>
                <CollapsibleContent className="grid border-t">
                    {props.rights.map((right) => (
                        <SwitchRow
                            key={right.name}
                            name={right.name}
                            about={right.about}
                            checked={right.on}
                            disabled={!right.change}
                            onChange={(on) => right.change?.(on)}
                        />
                    ))}
                    {props.more && <div className="px-4 pb-3">{props.more}</div>}
                </CollapsibleContent>
            </Collapsible>
        </li>
    )
}
