import { Checkbox } from "./ui/checkbox"
import { ChevronRight, FileText, Search, X } from "lucide-react"
import { Button } from "./ui/button"
import { Input } from "./ui/input"
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from "./ui/collapsible"
import { cn } from "./lib/utils"

export type PageNode = { id: string; title: string; children?: PageNode[] }

export function PageTree({
    pages,
    current,
    onSelect,
}: {
    pages: PageNode[]
    current: string
    onSelect: (id: string) => void
}) {
    return (
        <ul className="space-y-1 text-sm">
            {pages.map((page) => (
                <li key={page.id}>
                    <Collapsible defaultOpen>
                        <div
                            className={cn(
                                "flex items-center gap-1 rounded-md px-1 hover:bg-muted",
                                page.id === current && "bg-accent text-accent-foreground",
                            )}
                        >
                            {page.children?.length ? (
                                <CollapsibleTrigger
                                    render={
                                        <Button
                                            size="icon-xs"
                                            variant="ghost"
                                            aria-label={"Toggle " + page.title}
                                            className="aria-expanded:rotate-90"
                                        />
                                    }
                                >
                                    <ChevronRight />
                                </CollapsibleTrigger>
                            ) : (
                                <FileText size={15} className="mx-1 shrink-0 text-sky-500" />
                            )}
                            <button
                                className="flex-1 cursor-pointer truncate py-2 text-left"
                                aria-current={page.id === current ? "page" : undefined}
                                onClick={() => onSelect(page.id)}
                            >
                                {page.title}
                            </button>
                        </div>
                        {page.children?.length ? (
                            <CollapsibleContent className="ml-4 border-l pl-2">
                                <PageTree
                                    pages={page.children}
                                    current={current}
                                    onSelect={onSelect}
                                />
                            </CollapsibleContent>
                        ) : null}
                    </Collapsible>
                </li>
            ))}
        </ul>
    )
}

export function SearchField({
    label,
    value,
    onChange,
}: {
    label: string
    value: string
    onChange: (value: string) => void
}) {
    return (
        <div className="relative min-w-0 flex-1">
            <Search className="absolute top-2 left-3 size-4 text-muted-foreground" />
            <Input
                aria-label={label}
                className="px-9"
                placeholder={label + "…"}
                value={value}
                onChange={(e) => onChange(e.target.value)}
            />
            {value && (
                <Button
                    variant="ghost"
                    size="icon-xs"
                    className="absolute top-1 right-2"
                    aria-label="Clear search"
                    onClick={() => onChange("")}
                >
                    <X />
                </Button>
            )}
        </div>
    )
}

export function Checklist({
    entries,
    onChange,
}: {
    entries: { id: string; label: string; done: boolean }[]
    onChange: (id: string, done: boolean) => void
}) {
    return (
        <ul className="space-y-3">
            {entries.map((entry) => (
                <li key={entry.id} className="flex items-center gap-2 text-sm">
                    <Checkbox
                        aria-label={entry.label}
                        checked={entry.done}
                        onCheckedChange={(value) => onChange(entry.id, value === true)}
                    />
                    <span className={entry.done ? "text-muted-foreground line-through" : ""}>
                        {entry.label}
                    </span>
                </li>
            ))}
        </ul>
    )
}
