import { Button, Skeleton } from "@kam/ui"
import { Plus } from "@kam/ui/icons"
import { planNames, tabNames, type Kind } from "./planNames"

/**
 * Cycles or modules while the project loads: the header, the tabs and the New button are always the same, so they show
 * as themselves; the counts and the cards wait. The classes are those of Plans and PlanCard, so nothing moves.
 */
export function LoadingPlans({ kind }: { kind: Kind }) {
    const { title, about, Icon, tabs } = planNames[kind]
    return (
        <div className="min-h-0 flex-1 overflow-auto">
            <div className="mx-auto max-w-275 px-[clamp(16px,4vw,52px)] py-8">
                <section aria-label={title} aria-busy className="grid gap-4">
                    <header className="flex items-start justify-between gap-4">
                        <div>
                            <h2 className="flex items-center gap-3 text-xl font-semibold tracking-tight">
                                <Icon />
                                {title}
                            </h2>
                            <p className="text-xs text-ink-faint">{about}</p>
                        </div>
                        <Button size="sm" variant="outline" disabled>
                            <Plus /> New {kind}
                        </Button>
                    </header>
                    <div className="flex gap-1 border-b border-line">
                        {tabs.map((name, i) => (
                            <span
                                key={name}
                                className={
                                    "-mb-px flex items-center border-b-2 px-3 py-2 text-[13px] font-medium " +
                                    (i ? "border-transparent text-ink-faint" : "border-primary")
                                }
                            >
                                {tabNames[name]}
                                <Skeleton className="ml-1.5 h-4 w-5 rounded-[9px]" />
                            </span>
                        ))}
                    </div>
                    <ul className="grid gap-3" role="status" aria-label={"Loading " + title}>
                        {[34, 46, 28].map((width) => (
                            <li
                                key={width}
                                className="flex items-center gap-3.5 rounded-xl border border-line bg-panel px-4.5 py-3.5"
                            >
                                <Skeleton className="size-5 shrink-0 rounded-full" />
                                <span className="grid flex-1 gap-2">
                                    <Skeleton className="h-3.5" style={{ width: width + "%" }} />
                                    <Skeleton className="h-3 w-40" />
                                </span>
                                <span className="grid w-47.5 flex-none gap-2 max-[600px]:hidden">
                                    <Skeleton className="h-3 w-24" />
                                    <Skeleton className="h-1.5" />
                                </span>
                            </li>
                        ))}
                    </ul>
                </section>
            </div>
        </div>
    )
}
