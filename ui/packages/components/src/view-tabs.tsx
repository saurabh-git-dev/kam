import { Tabs, TabsList, TabsContent, TabsTrigger } from "./ui/tabs"
import type { ReactNode } from "react"

export type View = {
    id: string
    label: ReactNode
    content: ReactNode
    disabled?: boolean
}

export function ViewTabs({ label, views }: { label: string; views: View[] }) {
    const first = views.find((view) => !view.disabled)
    if (!first) return null
    return (
        <Tabs defaultValue={first.id}>
            <TabsList
                aria-label={label}
                className="slim-scrollbar no-scrollbar max-w-full overflow-auto"
            >
                {views.map((view) => (
                    <TabsTrigger
                        key={view.id}
                        value={view.id}
                        disabled={view.disabled}
                        className="gap-2"
                    >
                        {view.label}
                    </TabsTrigger>
                ))}
            </TabsList>
            {views.map((view) => (
                <TabsContent
                    keepMounted
                    key={view.id}
                    value={view.id}
                    className="mt-4 rounded-lg focus-visible:outline-2 focus-visible:outline-primary"
                >
                    {view.content}
                </TabsContent>
            ))}
        </Tabs>
    )
}
