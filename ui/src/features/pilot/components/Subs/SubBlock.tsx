import type { SessionFacts } from "@kam/api"
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from "@kam/ui"
import { ChevronRight } from "@kam/ui/icons"
import { useState } from "react"
import { useSubsContext } from "./context"
import { MissingCard, SubCard } from "./SubCard"
import { needsAttention, states, type State } from "./states"

/** Such as "3 collectors · 2 done · 1 working". */
export function countsOf(subs: SessionFacts[], collectors: boolean) {
    const name = collectors ? "collector" : "sub session"
    const parts = [subs.length + " " + name + (subs.length === 1 ? "" : "s")]
    if (subs.every((sub) => sub.state === "done")) return parts[0] + " · all done"
    for (const state of Object.keys(states) as State[]) {
        const n = subs.filter((sub) => sub.state === state).length
        if (n) parts.push(n + " " + states[state].label.toLowerCase())
    }
    return parts.join(" · ")
}

/** The sub sessions one step started, each as its card. Several fold to one line once all are done. */
export function SubBlock({ ids, collectors }: { ids: string[]; collectors: boolean }) {
    const context = useSubsContext()
    const found = ids.map((id) => context?.subs?.find((sub) => sub.id === id))
    const known = found.filter((sub) => sub !== undefined)
    const busy = known.some((sub) => sub.state === "working" || needsAttention(sub.state))
    // Open while anything in it works or needs a look, and as the person left it after that.
    const [chosen, setChosen] = useState<boolean>()
    const open = chosen ?? (busy || known.length < ids.length)
    const cards = (
        <div className="grid w-full gap-1.5">
            {ids.map((id, i) => {
                const sub = found[i]
                return sub ? (
                    <SubCard key={id} sub={sub} open={() => context?.open(id)} />
                ) : (
                    <MissingCard key={id} loading={!context?.subs} />
                )
            })}
        </div>
    )
    if (ids.length === 1) return cards
    return (
        <Collapsible open={open} onOpenChange={setChosen} className="w-full">
            <CollapsibleTrigger className="group/subs flex items-center gap-1 text-[13px] font-medium text-ink-faint">
                <ChevronRight
                    size={13}
                    className="transition-transform group-aria-expanded/subs:rotate-90"
                    aria-hidden
                />
                {known.length === ids.length
                    ? countsOf(known, collectors)
                    : ids.length + (collectors ? " collectors" : " sub sessions")}
            </CollapsibleTrigger>
            <CollapsibleContent className="mt-1.5">{cards}</CollapsibleContent>
        </Collapsible>
    )
}
