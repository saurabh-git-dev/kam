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
    Parent: [CornerLeftUp, "text-primary-text"],
    "Sub-item": [CornerDownRight, "text-dot-2"],
    Blocks: [OctagonMinus, "text-bad"],
    "Blocked by": [Ban, "text-warn"],
    Implements: [FileCheck, "text-ok"],
    "Implemented by": [ListChecks, "text-dot-3"],
    "Relates to": [Link2, "text-dot-1"],
    "Duplicate of": [Copy, "text-ink-faint"],
    "Has duplicate": [CopyPlus, "text-ink-faint"],
} as const

export type RelationLabel = keyof typeof relationIcons

export function RelationIcon({ label, size = 13 }: { label: RelationLabel; size?: number }) {
    const [Icon, color] = relationIcons[label]
    return <Icon size={size} aria-hidden="true" className={"shrink-0 " + color} />
}
