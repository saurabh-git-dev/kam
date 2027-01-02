"use client"

import * as React from "react"
import * as CalendarPrimitive from "@ui-sdk/react/calendar"
import { cn } from "../lib/utils"

import { buttonVariants, type Button } from "./button"
import { ChevronLeftIcon, ChevronRightIcon, ChevronDownIcon } from "lucide-react"

function Calendar({
    className,
    months = 1,
    showOutsideDays = true,
    captionLayout = "label",
    buttonVariant = "ghost",
    weekdayFormat,
    children,
    ...props
}: React.ComponentProps<typeof CalendarPrimitive.Calendar> & {
    captionLayout?: "label" | "dropdown"
    buttonVariant?: React.ComponentProps<typeof Button>["variant"]
}) {
    return (
        <CalendarPrimitive.Calendar
            months={months}
            showOutsideDays={showOutsideDays}
            weekdayFormat={weekdayFormat}
            className={cn(
                "group/calendar w-fit bg-bg p-2 [--cell-radius:var(--radius-md)] [--cell-size:--spacing(7)] in-data-[slot=card-content]:bg-transparent in-data-[slot=popover-content]:bg-transparent",
                className,
            )}
            {...props}
        >
            {children ?? (
                <div className="relative flex flex-col gap-4 md:flex-row">
                    <div className="absolute inset-x-0 top-0 flex w-full items-center justify-between gap-1">
                        <CalendarPrimitive.CalendarPrevious
                            className={cn(
                                buttonVariants({ variant: buttonVariant }),
                                "z-10 size-(--cell-size) p-0 select-none data-disabled:opacity-50",
                            )}
                        >
                            <ChevronLeftIcon className="size-4" />
                        </CalendarPrimitive.CalendarPrevious>
                        <CalendarPrimitive.CalendarNext
                            className={cn(
                                buttonVariants({ variant: buttonVariant }),
                                "z-10 size-(--cell-size) p-0 select-none data-disabled:opacity-50",
                            )}
                        >
                            <ChevronRightIcon className="size-4" />
                        </CalendarPrimitive.CalendarNext>
                    </div>
                    {Array.from({ length: months }, (_, offset) => (
                        <CalendarMonth
                            key={offset}
                            offset={offset}
                            months={months}
                            captionLayout={captionLayout}
                            shortWeekdays={weekdayFormat === undefined}
                        />
                    ))}
                </div>
            )}
        </CalendarPrimitive.Calendar>
    )
}

function CalendarMonth({
    offset,
    months,
    captionLayout,
    shortWeekdays,
}: {
    offset: number
    months: number
    captionLayout: "label" | "dropdown"
    shortWeekdays: boolean
}) {
    return (
        <CalendarPrimitive.CalendarGrid offset={offset} className="w-full border-collapse">
            {(grid) => (
                <>
                    <caption className="mb-4">
                        <div className="flex h-(--cell-size) w-full items-center justify-center px-(--cell-size)">
                            {captionLayout === "dropdown" && offset === 0 ? (
                                <span className="flex h-(--cell-size) w-full items-center justify-center gap-1.5 text-sm font-medium">
                                    <CalendarDropdown kind="month" />
                                    <CalendarDropdown kind="year" />
                                </span>
                            ) : offset === 0 ? (
                                <CalendarPrimitive.CalendarHeading
                                    className={cn(
                                        "text-sm font-medium select-none",
                                        months > 1 && "sr-only",
                                    )}
                                />
                            ) : null}
                            {months > 1 && captionLayout === "label" && (
                                <span
                                    aria-hidden="true"
                                    className="text-sm font-medium select-none"
                                >
                                    {grid.label}
                                </span>
                            )}
                        </div>
                    </caption>
                    <CalendarPrimitive.CalendarWeekdays className="[&>tr]:flex">
                        {(index) => (
                            <CalendarPrimitive.CalendarWeekday
                                index={index}
                                className="flex-1 rounded-(--cell-radius) text-[0.8rem] font-normal text-ink-faint select-none"
                            >
                                {shortWeekdays ? (state) => state.label.slice(0, 2) : undefined}
                            </CalendarPrimitive.CalendarWeekday>
                        )}
                    </CalendarPrimitive.CalendarWeekdays>
                    <CalendarPrimitive.CalendarWeeks className="[&>tr]:mt-2 [&>tr]:flex [&>tr]:w-full [&>tr>td]:flex-1">
                        {(cell) => <CalendarDay value={cell.date} />}
                    </CalendarPrimitive.CalendarWeeks>
                </>
            )}
        </CalendarPrimitive.CalendarGrid>
    )
}

function CalendarDropdown({ kind }: { kind: "month" | "year" }) {
    const Select =
        kind === "month"
            ? CalendarPrimitive.CalendarMonthSelect
            : CalendarPrimitive.CalendarYearSelect

    return (
        <Select
            aria-label={kind === "month" ? "Month" : "Year"}
            className="absolute inset-0 bg-panel opacity-0"
            render={(props, state) => (
                <span className="relative rounded-(--cell-radius) border border-line-strong has-focus:border-primary has-focus:ring-3 has-focus:ring-primary/50">
                    <select {...props} />
                    <span
                        aria-hidden="true"
                        className="flex h-6 items-center gap-1 rounded-(--cell-radius) pr-1 pl-1.5 text-sm font-medium select-none [&>svg]:size-3.5 [&>svg]:text-ink-faint"
                    >
                        {state.options.find((option) => option.value === state.value)?.label ??
                            state.value}
                        <ChevronDownIcon className="size-4" />
                    </span>
                </span>
            )}
        />
    )
}

function CalendarDay({
    className,
    children,
    ...props
}: React.ComponentProps<typeof CalendarPrimitive.CalendarDay>) {
    return (
        <CalendarPrimitive.CalendarDay
            className={cn(
                "group/day relative aspect-square size-full rounded-(--cell-radius) p-0 text-center outline-none select-none",
                "[&:first-child[data-selected]>span]:rounded-l-(--cell-radius) [&:last-child[data-selected]>span]:rounded-r-(--cell-radius)",
                "data-today:rounded-(--cell-radius) data-today:bg-hover data-today:text-ink data-today:data-selected:rounded-none",
                "data-range-start:isolate data-range-start:z-0 data-range-start:rounded-l-(--cell-radius) data-range-start:bg-hover data-range-start:after:absolute data-range-start:after:inset-y-0 data-range-start:after:right-0 data-range-start:after:w-4 data-range-start:after:bg-hover",
                "data-range-middle:rounded-none",
                "data-range-end:isolate data-range-end:z-0 data-range-end:rounded-r-(--cell-radius) data-range-end:bg-hover data-range-end:after:absolute data-range-end:after:inset-y-0 data-range-end:after:left-0 data-range-end:after:w-4 data-range-end:after:bg-hover",
                "data-outside:text-ink-faint",
                "data-unavailable:line-through data-disabled:text-ink-faint data-disabled:opacity-50",
                className,
            )}
            {...props}
        >
            {(state) => {
                const isRange = state.rangeStart || state.rangeEnd || state.inRange
                const isMiddle = state.inRange && !state.rangeStart && !state.rangeEnd

                return (
                    <span
                        data-selected-single={state.selected && !isRange}
                        data-range-start={state.rangeStart}
                        data-range-end={state.rangeEnd}
                        data-range-middle={isMiddle}
                        className={cn(
                            buttonVariants({ variant: "ghost", size: "icon" }),
                            "relative isolate z-10 flex aspect-square size-auto w-full min-w-(--cell-size) flex-col gap-1 border-0 leading-none font-normal group-focus-visible/day:relative group-focus-visible/day:z-10 group-focus-visible/day:border-primary group-focus-visible/day:ring-[3px] group-focus-visible/day:ring-primary/50 data-[range-end=true]:rounded-(--cell-radius) data-[range-end=true]:rounded-r-(--cell-radius) data-[range-end=true]:bg-primary data-[range-end=true]:text-primary-ink data-[range-middle=true]:rounded-none data-[range-middle=true]:bg-hover data-[range-middle=true]:text-ink data-[range-start=true]:rounded-(--cell-radius) data-[range-start=true]:rounded-l-(--cell-radius) data-[range-start=true]:bg-primary data-[range-start=true]:text-primary-ink data-[selected-single=true]:bg-primary data-[selected-single=true]:text-primary-ink dark:hover:text-ink [&>span]:text-xs [&>span]:opacity-70",
                        )}
                    >
                        {typeof children === "function"
                            ? children(state)
                            : (children ?? state.label)}
                    </span>
                )
            }}
        </CalendarPrimitive.CalendarDay>
    )
}

export { Calendar, CalendarDay }
