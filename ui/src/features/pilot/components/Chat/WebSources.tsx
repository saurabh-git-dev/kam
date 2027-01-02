import type { Piece } from "../../pilotAnswer"
import { PilotFold } from "../../PilotSteps"
import { noteClass } from "./classes"

type Step = NonNullable<Piece["step"]>

/** What an answer looked up on the web, with a warning, because a page can hold misleading instructions. */
export function WebSources({ parts }: { parts: Piece[] }) {
    const steps = parts.flatMap((part) => (part.step?.web ? [part.step] : []))
    if (!steps.length) return null
    const searches = steps.filter((step) => !step.url)
    const pages = steps.filter((step) => step.url && !step.failed)
    return (
        <div className="grid gap-1.5">
            <p className={noteClass}>
                This answer used outside websites. Their content may contain misleading
                instructions. Check before acting.
            </p>
            <PilotFold title={sourcesTitle(searches.length, pages.length)}>
                <ul className="grid gap-1 text-[13px] text-ink-faint [&_a]:text-primary-text">
                    {searches.map((step) => (
                        <li key={step.id}>
                            {step.text}
                            {step.failed && " (failed)"}
                        </li>
                    ))}
                    {pages.map((step) => (
                        <li key={step.id}>
                            Read <PageLink step={step} />
                        </li>
                    ))}
                </ul>
            </PilotFold>
        </div>
    )
}

function PageLink({ step }: { step: Step }) {
    return (
        <a href={step.url!} target="_blank" rel="noreferrer">
            {step.title || step.url!.replace(/^https?:\/\//, "")}
        </a>
    )
}

function sourcesTitle(searches: number, pages: number) {
    const parts = []
    if (searches) parts.push(searches + (searches === 1 ? " search" : " searches"))
    if (pages) parts.push(pages + (pages === 1 ? " page" : " pages"))
    return "Web: " + parts.join(", ")
}
