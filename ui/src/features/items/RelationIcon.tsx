import {
    CornerLeftUp,
    CornerDownRight,
    OctagonMinus,
    Ban,
    FileCheck,
    ListChecks,
    Link2,
    Copy,
    CopyPlus,
} from "@kam/ui/icons"

const relationIcons = {
    Parent: [CornerLeftUp, "text-blue-600 dark:text-blue-400"],
    "Sub-item": [CornerDownRight, "text-violet-600 dark:text-violet-400"],
    Blocks: [OctagonMinus, "text-red-600 dark:text-red-400"],
    "Blocked by": [Ban, "text-orange-600 dark:text-orange-400"],
    Implements: [FileCheck, "text-emerald-600 dark:text-emerald-400"],
    "Implemented by": [ListChecks, "text-teal-600 dark:text-teal-400"],
    "Relates to": [Link2, "text-sky-600 dark:text-sky-400"],
    "Duplicate of": [Copy, "text-slate-600 dark:text-slate-400"],
    "Has duplicate": [CopyPlus, "text-slate-600 dark:text-slate-400"],
} as const

export type RelationLabel = keyof typeof relationIcons

export function RelationIcon({ label, size = 13 }: { label: RelationLabel; size?: number }) {
    const [Icon, color] = relationIcons[label]
    return <Icon size={size} aria-hidden="true" className={"shrink-0 " + color} />
}
