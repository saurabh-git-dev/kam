import { Picker, Tooltip, TooltipContent, TooltipTrigger, type ListOption } from "@kam/ui"
import { ChevronDown } from "@kam/ui/icons"
import type { ComponentProps, ReactNode } from "react"
import { Faces } from "../../../../shared/components/People"
import { useMe } from "../../../../shared/lib/me"
import { field, multiLook, pickLook } from "./styles"

/** group: the heading an option is listed under; options of one group follow each other. keywords: more words the
 * search matches besides text. */
export type Option = {
    id: string
    text: string
    icon?: ReactNode
    hint?: ReactNode
    keywords?: string
    selected: boolean
    group?: string
}

// The role of someone who only reads in the project, such as "Viewer"; empty when they may change items.
type Assignee = { id: string; name: string; readOnly?: string }

export function personOption(person: Assignee, selected: boolean): Option {
    return {
        id: person.id,
        text: person.name,
        selected,
        // The name is the option's own text; the face would say it twice.
        icon: (
            <span aria-hidden className="contents">
                <Faces people={[person]} />
            </span>
        ),
        hint: person.readOnly && person.readOnly + " · read only",
    }
}

/** A label in a picker, with the coloured dot it has on its pill (R19). */
export function labelOption(
    label: { id: string; name: string; color?: string },
    selected: boolean,
): Option {
    return {
        id: label.id,
        text: label.name,
        selected,
        icon: (
            <span
                aria-hidden
                className="m-1 size-2 shrink-0 rounded-full"
                style={{ backgroundColor: label.color }}
            />
        ),
    }
}

/** The people in the order a picker lists them: the signed-in person first. */
export function useMeFirst<T extends { id: string }>(people: T[]) {
    const me = useMe().data?.id
    return people.toSorted((a, b) => Number(b.id === me) - Number(a.id === me))
}

/** The trigger, with the full list of names in a tooltip when they don't fit on it. */
function HintButton({ hint, ...props }: ComponentProps<"button"> & { hint?: string[] }) {
    const button = <button type="button" {...props} />
    if (!hint?.length) return button
    return (
        <Tooltip delay={180} disabled={props["aria-expanded"] === true}>
            <TooltipTrigger render={<span className="inline-flex" />}>{button}</TooltipTrigger>
            <TooltipContent
                className="z-75 w-max max-w-[min(90vw,var(--available-width,90vw))] shadow-[0_3px_12px_#0002]"
                sideOffset={8}
            >
                <span className="grid max-h-[min(45dvh,calc(var(--available-height,50dvh)-14px))] max-w-full gap-0.75 overflow-auto whitespace-nowrap">
                    {hint.map((person, i) => (
                        <span key={i}>{person}</span>
                    ))}
                </span>
            </TooltipContent>
        </Tooltip>
    )
}

export function ItemPicker({
    title,
    name,
    fieldId,
    container,
    hint,
    shortcut,
    options,
    children,
    onChoose,
    busy,
    disabled,
    multiple = false,
    search,
    onSearch,
    look,
    chevron = true,
}: {
    title: string
    name: string
    fieldId?: string
    container?: HTMLElement | null
    hint?: string[]
    shortcut?: string
    options: Option[]
    children: ReactNode
    onChoose: (id: string) => void
    busy: boolean
    disabled: boolean
    multiple?: boolean
    /** Always show the search field; by default it shows above 7 options. */
    search?: boolean
    /** Runs as the search text changes, and with "" when the list closes. */
    onSearch?: (text: string) => void
    look?: string
    chevron?: boolean
}) {
    // data-look is what the open item styles its pickers by.
    const own = !look && !fieldId
    const listed: ListOption[] = options.map((one) => ({
        value: one.id,
        label: one.text,
        icon: one.icon,
        hint: one.hint,
        keywords: one.keywords,
        group: one.group,
    }))
    return (
        <>
            {fieldId && <label htmlFor={fieldId}>{title}</label>}
            <Picker
                label={title}
                options={listed}
                value={options.filter((one) => one.selected).map((one) => one.id)}
                multiple={multiple}
                search={search}
                onSearch={onSearch}
                onOpenChange={(open) => !open && onSearch?.("")}
                container={container}
                disabled={disabled}
                fit={!!fieldId}
                onChange={(id) => {
                    if (!busy) onChoose(id)
                }}
                trigger={
                    <HintButton
                        hint={hint}
                        id={fieldId}
                        name={name}
                        aria-label={title}
                        aria-keyshortcuts={shortcut}
                        className={fieldId ? field : (look ?? (multiple ? multiLook : pickLook))}
                        data-look={own ? (multiple ? "multi" : "pick") : undefined}
                    >
                        {children}
                        {(fieldId || (chevron && !multiple)) && !disabled && (
                            <ChevronDown size={14} />
                        )}
                    </HintButton>
                }
            />
        </>
    )
}
