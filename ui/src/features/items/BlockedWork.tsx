import { useEffect, useState } from "react"
import { PageOrCard } from "../settings/SettingsParts"
import type { QueryKey } from "@tanstack/react-query"
import { useAction } from "../../shared/api/useAction"
import { ErrorText } from "../../shared/components/ErrorText"
import {
    AlertDialog,
    AlertDialogContent,
    AlertDialogDescription,
    AlertDialogHeader,
    AlertDialogTitle,
    Button,
    NativeSelect,
    NativeSelectOption,
} from "@kam/ui"
import { AppLink } from "../../shared/components/AppLink"
import { Refused } from "../../shared/lib/request"
import { setBlockedRuleOptions } from "../../shared/api/hooks/projects"
import { productName } from "../../shared/lib/product"

// Completing work that waits for something else: the question, and the choice of each project.

type BlockedRule = "inform" | "warn" | "strict"
type Blocked = {
    rule: BlockedRule
    items: { key: string; blockers: { key: string; title: string }[]; hidden: number }[]
}

let ask: ((blocked: Blocked) => Promise<boolean>) | undefined

/**
 * Sends a move. When open work blocks it, this asks first, and sends it again with anyway if the person wants to go
 * on; otherwise kam's refusal stands.
 */
export async function sendMove<T>(send: (anyway?: true) => Promise<T>): Promise<T> {
    try {
        return await send()
    } catch (problem) {
        const blocked =
            problem instanceof Refused && problem.status === 409
                ? (problem.problem?.blocked as Blocked | undefined)
                : undefined
        if (!blocked || !ask || !(await ask(blocked))) throw problem
        return send(true)
    }
}

const path = (key: string) => {
    const at = key.lastIndexOf("-")
    return `/projects/${key.slice(0, at)}?item=${key}`
}

/** The question itself. It is on every page once. */
export function BlockedQuestion() {
    const [open, setOpen] = useState<{ blocked: Blocked; answer: (yes: boolean) => void }>()
    useEffect(() => {
        ask = (blocked) =>
            new Promise((resolve) =>
                setOpen({
                    blocked,
                    answer: (yes) => {
                        setOpen(undefined)
                        resolve(yes)
                    },
                }),
            )
        return () => void (ask = undefined)
    }, [])
    if (!open) return null
    const { rule, items } = open.blocked
    const strict = rule === "strict"
    return (
        <AlertDialog open onOpenChange={(stays) => !stays && open.answer(false)}>
            <AlertDialogContent className="max-h-[90dvh] overflow-y-auto">
                <AlertDialogHeader>
                    <AlertDialogTitle>
                        {items.length === 1
                            ? items[0].key + " is still blocked"
                            : items.length + " items are still blocked"}
                    </AlertDialogTitle>
                    <AlertDialogDescription>
                        {strict
                            ? "In this project, the work below has to be finished first. Nothing was changed."
                            : "The work below is still open. You can complete it anyway."}
                    </AlertDialogDescription>
                </AlertDialogHeader>
                <ul className="grid max-h-[40dvh] gap-2 overflow-auto text-sm">
                    {items.map((item) => (
                        <li key={item.key} className="min-w-0">
                            {items.length > 1 && <strong>{item.key} waits for</strong>}
                            <ul className="grid gap-1">
                                {item.blockers.map((one) => (
                                    <li key={one.key} className="min-w-0 truncate">
                                        <AppLink
                                            href={path(one.key)}
                                            onClick={() => open.answer(false)}
                                            className="text-accent hover:underline"
                                        >
                                            {one.key}
                                        </AppLink>{" "}
                                        {one.title}
                                    </li>
                                ))}
                                {item.hidden > 0 && (
                                    <li className="text-muted">
                                        {item.blockers.length > 0 && "and "}
                                        {item.hidden === 1
                                            ? "1 item that you can’t open"
                                            : item.hidden + " items that you can’t open"}
                                    </li>
                                )}
                            </ul>
                        </li>
                    ))}
                </ul>
                <footer className="flex justify-end gap-2">
                    <Button autoFocus variant="outline" onClick={() => open.answer(false)}>
                        {strict ? "Close" : "Cancel"}
                    </Button>
                    {!strict && <Button onClick={() => open.answer(true)}>Complete anyway</Button>}
                </footer>
            </AlertDialogContent>
        </AlertDialog>
    )
}

const rules: Record<BlockedRule, [string, string]> = {
    inform: ["Allow it", "Nothing is asked. The board still shows what is blocked."],
    warn: ["Warn first", `${productName} lists the open work and asks whether to go on.`],
    strict: ["Don’t allow it", "The open work has to be finished, cancelled or unlinked first."],
}

export function BlockedSettings({
    projectKey,
    boardKey,
    rule,
    canManage,
    page,
}: {
    projectKey: string
    boardKey: QueryKey
    rule: BlockedRule
    canManage: boolean
    page?: boolean
}) {
    const save = useAction(setBlockedRuleOptions(projectKey), [boardKey])
    return (
        <PageOrCard
            page={page}
            title="Blocked work"
            about="What happens when someone completes an item that other open work blocks."
            action={
                <NativeSelect
                    // Its own width: beside the long description it would be squeezed until "Warn first" is cut.
                    className="shrink-0"
                    aria-label="Completing blocked work"
                    value={rule}
                    disabled={!canManage || save.isPending}
                    onChange={(event) => save.mutate(event.target.value as BlockedRule)}
                >
                    {Object.entries(rules).map(([id, [name]]) => (
                        <NativeSelectOption key={id} value={id}>
                            {name}
                        </NativeSelectOption>
                    ))}
                </NativeSelect>
            }
        >
            <footer>
                <small className="text-xs text-muted">{rules[rule][1]}</small>
                <ErrorText error={save.error} />
            </footer>
        </PageOrCard>
    )
}
