import * as React from "react"
import { ChevronDownIcon, MoreHorizontalIcon } from "lucide-react"

import { Kbd } from "./kbd"
import { Menu } from "./menu"
import { Tooltip, TooltipContent, TooltipTrigger } from "./tooltip"

/** One formatting action of the comment editor, such as bold or a checklist. group: Text, Blocks, Lists, Insert… */
type EditorTool = {
    id: string
    label: string
    icon: React.ReactNode
    group: string
    shortcut?: string
}

type EditorBarProps = {
    tools: EditorTool[]
    /** The tools that get their own button, by id; the rest are under More. By default every tool. */
    shown?: string[]
    /** buttons: a button per shown tool, grouped. groups: one menu per group. */
    layout?: "buttons" | "groups"
    /** The tools that are on where the cursor is, such as bold inside bold text. */
    pressed?: string[]
    onRun: (id: string) => void
    /** Quiet text at the right end, such as a hint that / lists everything. Hidden on a phone, where the tools need the row. */
    end?: React.ReactNode
    /** A button at the very end, on a phone too, kept in sight when the tools need more room than the row has. */
    last?: React.ReactNode
    label?: string
}

const toolLook =
    "inline-flex h-7 min-w-7 shrink-0 pointer-coarse:h-ctl-lg items-center justify-center gap-1.5 rounded-md px-1.5 text-xs font-medium text-ink-faint focus-ring transition-colors duration-120 hover:bg-hover hover:text-ink aria-expanded:bg-hover aria-expanded:text-ink aria-pressed:bg-hover aria-pressed:text-ink [&_svg]:pointer-events-none [&_svg]:shrink-0 [&_svg:not([class*='size-'])]:size-4"

// Pressing a tool must not take focus or the selection from the text it formats.
const keepSelection = (event: React.MouseEvent) => event.preventDefault()

function Tip({
    tip,
    shortcut,
    children,
}: {
    tip: string
    shortcut?: string
    children: React.ReactNode
}) {
    return (
        <Tooltip delay={400}>
            <TooltipTrigger render={<span className="inline-flex" />}>{children}</TooltipTrigger>
            <TooltipContent>
                {tip}
                {shortcut && <Kbd>{shortcut}</Kbd>}
            </TooltipContent>
        </Tooltip>
    )
}

const toolButton = (
    name: string,
    children: React.ReactNode,
    props?: React.ComponentProps<"button">,
) => (
    <button
        type="button"
        aria-label={name}
        onMouseDown={keepSelection}
        className={toolLook}
        {...props}
    >
        {children}
    </button>
)

const menuItems = (tools: EditorTool[], onRun: (id: string) => void, grouped: boolean) =>
    tools.map((tool) => ({
        value: tool.id,
        label: tool.label,
        icon: tool.icon,
        shortcut: tool.shortcut,
        group: grouped ? tool.group : undefined,
        onSelect: () => onRun(tool.id),
    }))

// The left and right arrows move between the bar's buttons, as in any toolbar.
function moveFocus(event: React.KeyboardEvent<HTMLDivElement>) {
    if (event.key !== "ArrowLeft" && event.key !== "ArrowRight") return
    const buttons = [...event.currentTarget.querySelectorAll<HTMLButtonElement>("button")]
    const at = buttons.indexOf(document.activeElement as HTMLButtonElement)
    if (at < 0) return
    event.preventDefault()
    const step = event.key === "ArrowRight" ? 1 : -1
    buttons[(at + step + buttons.length) % buttons.length]?.focus()
}

/** The comment editor's toolbar. Which tools it shows, and how, comes from the person's settings through props. */
function EditorBar({
    tools,
    shown,
    layout = "buttons",
    pressed,
    onRun,
    end,
    last,
    label = "Formatting",
}: EditorBarProps) {
    const groups = [...new Set(tools.map((tool) => tool.group))]
    const front = shown ? tools.filter((tool) => shown.includes(tool.id)) : tools
    const rest = tools.filter((tool) => !front.includes(tool))
    return (
        <div
            role="toolbar"
            tabIndex={-1}
            aria-label={label}
            onKeyDown={moveFocus}
            className="flex flex-wrap items-center gap-0.5 border-b border-line px-1.5 py-1"
        >
            {layout === "groups"
                ? groups.map((group) => {
                      const members = tools.filter((tool) => tool.group === group)
                      return (
                          <Menu
                              key={group}
                              label={group}
                              items={menuItems(members, onRun, false)}
                              search={false}
                              trigger={toolButton(
                                  group,
                                  <>
                                      {members[0].icon}
                                      {group}
                                      <ChevronDownIcon className="size-3" />
                                  </>,
                              )}
                          />
                      )
                  })
                : front.map((tool, n) => (
                      <React.Fragment key={tool.id}>
                          {n > 0 && tool.group !== front[n - 1].group && (
                              <span aria-hidden className="mx-1 h-4 w-px bg-line-strong" />
                          )}
                          <Tip tip={tool.label} shortcut={tool.shortcut}>
                              {toolButton(tool.label, tool.icon, {
                                  "aria-keyshortcuts": tool.shortcut,
                                  "aria-pressed": pressed && pressed.includes(tool.id),
                                  onClick: () => onRun(tool.id),
                              })}
                          </Tip>
                      </React.Fragment>
                  ))}
            {layout === "buttons" && rest.length > 0 && (
                <Tip tip={`More formatting (${rest.length})`}>
                    <Menu
                        label="More formatting"
                        items={menuItems(rest, onRun, true)}
                        trigger={toolButton("More formatting", <MoreHorizontalIcon />)}
                    />
                </Tip>
            )}
            {end && (
                <span className="ml-auto inline-flex items-center gap-1 px-1 text-xs text-ink-faint max-md:hidden">
                    {end}
                </span>
            )}
            {last && (
                <span className="sticky right-0 ml-auto inline-flex flex-none bg-panel md:ml-0">
                    {last}
                </span>
            )}
        </div>
    )
}

export { EditorBar, type EditorBarProps, type EditorTool }
