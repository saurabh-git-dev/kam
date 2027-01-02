"use client"

import * as React from "react"
import * as TabsPrimitive from "@ui-sdk/react/tabs"
import { cva, type VariantProps } from "class-variance-authority"
import { cn } from "../lib/utils"

function Tabs({
    className,
    orientation = "horizontal",
    ...props
}: React.ComponentProps<typeof TabsPrimitive.Tabs>) {
    return (
        <TabsPrimitive.Tabs
            orientation={orientation}
            className={cn("group/tabs flex gap-2 data-horizontal:flex-col", className)}
            {...props}
        />
    )
}

const tabsListVariants = cva(
    "group/tabs-list inline-flex w-fit items-center justify-center rounded-md text-ink-faint group-data-horizontal/tabs:h-ctl-sm group-data-vertical/tabs:h-fit group-data-vertical/tabs:flex-col data-[variant=line]:rounded-none pointer-coarse:group-data-horizontal/tabs:h-ctl-lg",
    {
        variants: {
            variant: {
                default: "gap-0.5 bg-hover p-0.5",
                line: "gap-4 bg-transparent group-data-horizontal/tabs:h-ctl",
                // Filters with counts, such as an item's feed: the chosen one is a soft accent pill.
                pill: "gap-1 bg-transparent",
            },
        },
        defaultVariants: {
            variant: "default",
        },
    },
)

function TabsList({
    className,
    variant = "default",
    ...props
}: React.ComponentProps<typeof TabsPrimitive.TabsList> & VariantProps<typeof tabsListVariants>) {
    return (
        <TabsPrimitive.TabsList
            data-variant={variant}
            className={cn(tabsListVariants({ variant }), className)}
            {...props}
        />
    )
}

function TabsTrigger({ className, ...props }: React.ComponentProps<typeof TabsPrimitive.TabsTab>) {
    return (
        <TabsPrimitive.TabsTab
            className={cn(
                "relative inline-flex h-full flex-1 items-center justify-center gap-1.5 rounded-sm px-2.5 text-sm font-medium whitespace-nowrap text-ink-faint focus-ring transition-[background-color,color] duration-120 ease-out group-data-vertical/tabs:w-full group-data-vertical/tabs:justify-start hover:text-ink disabled:pointer-events-none disabled:opacity-50 aria-disabled:pointer-events-none aria-disabled:opacity-50 motion-reduce:transition-none [&_svg]:pointer-events-none [&_svg]:shrink-0 [&_svg:not([class*='size-'])]:size-4",
                "group-data-[variant=line]/tabs-list:px-0 aria-selected:text-ink group-data-[variant=default]/tabs-list:aria-selected:bg-panel group-data-[variant=default]/tabs-list:aria-selected:shadow-raised",
                "group-data-[variant=pill]/tabs-list:flex-none group-data-[variant=pill]/tabs-list:rounded-md group-data-[variant=pill]/tabs-list:px-2 group-data-[variant=pill]/tabs-list:hover:bg-hover group-data-[variant=pill]/tabs-list:aria-selected:bg-primary-soft group-data-[variant=pill]/tabs-list:aria-selected:text-primary-text",
                "after:absolute after:bg-primary after:opacity-0 group-data-horizontal/tabs:after:inset-x-0 group-data-horizontal/tabs:after:-bottom-px group-data-horizontal/tabs:after:h-0.5 group-data-vertical/tabs:after:inset-y-0 group-data-vertical/tabs:after:-right-1 group-data-vertical/tabs:after:w-0.5 group-data-[variant=line]/tabs-list:aria-selected:after:opacity-100",
                className,
            )}
            {...props}
        />
    )
}

function TabsContent({
    className,
    ...props
}: React.ComponentProps<typeof TabsPrimitive.TabsPanel>) {
    return (
        <TabsPrimitive.TabsPanel
            className={cn("flex-1 rounded-lg text-sm focus-ring", className)}
            {...props}
        />
    )
}

export { Tabs, TabsList, TabsTrigger, TabsContent, tabsListVariants }
