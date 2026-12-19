import type { Detail } from "./context"

export const relationNames = {
    blocks: "Blocks",
    blocked_by: "Blocked by",
    implements: "Implements",
    implemented_by: "Implemented by",
    related: "Relates to",
    duplicate: "Duplicate of",
} as const
export type RelationKind = keyof typeof relationNames
export type Relation = Detail["relations"][number]

/** The kind as seen from this item: a relation that points here reads the other way. */
export function relationKey({ kind, outgoing }: Relation): RelationKind {
    if (!outgoing && kind === "blocks") return "blocked_by"
    if (!outgoing && kind === "implements") return "implemented_by"
    return kind as RelationKind
}

export function relationLabel(relation: Relation) {
    return relation.directed && !relation.outgoing
        ? "Has duplicate"
        : relationNames[relationKey(relation)]
}

export const parentConflict = "Choose a parent outside this item’s sub-items."
export const relationConflict = "That relationship already exists."
