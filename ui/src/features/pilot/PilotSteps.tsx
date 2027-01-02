import { useState, type ReactNode } from "react"
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from "@kam/ui"
import { Check, ChevronRight, CircleAlert, RefreshCw } from "@kam/ui/icons"
import { AppLink } from "../../shared/components/AppLink"
import { ItemKeyLink } from "../../shared/editor/ItemReferences"
import { stepsTitle } from "./components/Chat/answerBlocks"
import { useSubsContext } from "./components/Subs/context"
import type { Piece } from "./pilotAnswer"
import { chatAddress } from "../../shared/lib/chatAddress"

export const endings: Record<string, string> = {
    stopped: "You stopped this answer.",
    cut_off: "This answer reached its length limit and stopped here.",
    declined: "The model declined to answer this.",
    limit: "A limit was reached before this answer was finished.",
    failed: "The model did not finish this answer.",
    empty: "This ended without an answer: the model looked things up and then wrote nothing.",
}

type Step = NonNullable<Piece["step"]>

function StepIcon({ step }: { step: Step }) {
    if (step.running)
        return (
            <RefreshCw
                size={13}
                className="relative top-0.5 animate-spin motion-reduce:animate-none"
                aria-label="Working"
            />
        )
    const Icon = step.failed ? CircleAlert : Check
    return <Icon size={13} className="relative top-0.5" aria-hidden />
}

/** The preview shows only while it is closed. */
export function PilotFold({
    title,
    preview,
    children,
}: {
    title: string
    preview?: string
    children: ReactNode
}) {
    const [open, setOpen] = useState(false)
    return (
        <Collapsible open={open} onOpenChange={setOpen} className="max-w-full">
            <CollapsibleTrigger className="group/steps flex items-center gap-1 text-[13px] font-medium text-ink-faint">
                <ChevronRight
                    size={13}
                    className="transition-transform group-aria-expanded/steps:rotate-90"
                    aria-hidden
                />
                {title}
            </CollapsibleTrigger>
            {preview && !open && (
                <p className="mt-0.5 truncate pl-4.25 text-[13px] text-ink-faint">{preview}</p>
            )}
            <CollapsibleContent className="mt-1.5 pl-3">{children}</CollapsibleContent>
        </Collapsible>
    )
}

/** The steps one under the other. A step about one of the session's sub sessions opens it beside the chat. */
export function StepList({ steps }: { steps: Step[] }) {
    const context = useSubsContext()
    const here = (session: string) => context?.subs?.some((sub) => sub.id === session)
    return (
        <ul className="grid gap-1.25 text-[13px] text-ink-faint [&_a:not(.mention)]:text-primary-text">
            {steps.map((step) => (
                <li key={step.id} className="flex items-baseline gap-1.75">
                    <StepIcon step={step} />
                    <span>
                        {step.text} {step.item && <ItemKeyLink label={step.item} full />}
                        {step.page && step.title && (
                            <AppLink href={"/wiki?page=" + step.page}>{step.title}</AppLink>
                        )}
                        {step.session && !step.failed && here(step.session) && (
                            <button
                                type="button"
                                className="text-primary-text underline"
                                onClick={() => context?.open(step.session!)}
                            >
                                Open it
                            </button>
                        )}
                        {step.session && !step.failed && !here(step.session) && (
                            <AppLink href={chatAddress(step.session)}>Open it</AppLink>
                        )}
                        {step.url && (
                            <a href={step.url} target="_blank" rel="noreferrer">
                                {step.title || step.url.replace(/^https?:\/\//, "")}
                            </a>
                        )}
                        {step.failed &&
                            (step.item || step.page || step.url) &&
                            " (nothing available)"}
                    </span>
                </li>
            ))}
        </ul>
    )
}

export function Steps({ steps }: { steps: Step[] }) {
    const list = <StepList steps={steps} />
    if (steps.length < 4 || steps.some((step) => step.running)) return list
    return <PilotFold title={stepsTitle(steps)}>{list}</PilotFold>
}
