import { Collapsible, CollapsibleContent, CollapsibleTrigger, cn } from "@kam/ui"
import { ChevronRight } from "@kam/ui/icons"
import type { Template, TemplateChange } from "../../Templates"
import { TemplateForm } from "./TemplateForm"
import { EmptyNote } from "../../../settings/SettingsParts"
import { listBox } from "./styles"

const trigger = cn(
    "group flex w-full items-center gap-2 px-4 py-2.5 text-left text-sm font-medium hover:bg-hover",
)
const chevron = cn("text-ink-faint transition-transform group-aria-expanded:rotate-90")

export function Templates({
    templates,
    labels,
    pending,
    save,
}: {
    templates: Template[]
    labels: { id: string; name: string }[]
    pending: boolean
    save: (change: TemplateChange, onSuccess?: () => void) => void
}) {
    const form = { labels, pending, save }
    return (
        <div className="grid gap-6">
            {templates.length ? (
                <ul className={listBox}>
                    {templates.map((template) => (
                        <li key={template.id}>
                            <Collapsible>
                                <CollapsibleTrigger className={trigger}>
                                    <ChevronRight size={14} className={chevron} />
                                    {template.name}
                                </CollapsibleTrigger>
                                <CollapsibleContent className="px-4">
                                    <TemplateForm template={template} {...form} />
                                </CollapsibleContent>
                            </Collapsible>
                        </li>
                    ))}
                </ul>
            ) : (
                <EmptyNote>
                    <p>No templates yet. Add the first one below.</p>
                </EmptyNote>
            )}
            <Collapsible
                className="rounded-xl border border-line bg-panel"
                defaultOpen={!templates.length}
            >
                <CollapsibleTrigger className={trigger}>
                    <ChevronRight size={14} className={chevron} />
                    New template
                </CollapsibleTrigger>
                <CollapsibleContent className="px-4">
                    <TemplateForm {...form} />
                </CollapsibleContent>
            </Collapsible>
        </div>
    )
}
