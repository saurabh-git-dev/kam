import { Button, NativeSelect, NativeSelectOption } from "@kam/ui"
import { Trash2 } from "@kam/ui/icons"
import { useQuery } from "@tanstack/react-query"
import { useState } from "react"
import {
    membersOptions,
    projectKeys,
    removeMemberOptions,
    setMemberOptions,
} from "../../../../shared/api/hooks/projects"
import { useAction } from "../../../../shared/api/useAction"
import { confirm } from "../../../../shared/lib/confirm"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { Steps, useRoles } from "../../../settings/SettingsParts"

/** What a choice is, beside its name, when it isn't a person. */
function kindOf(one: { bot: boolean; machine: boolean }) {
    if (one.bot) return " (bot)"
    return one.machine ? " (machine account)" : ""
}

/** Who can open the project and their roles first, with the bots that act for whoever asks; then, for people who
 * manage it, adding someone or a bot in two steps. */
export function Members({
    projectKey,
    workspace,
    canManage,
}: {
    workspace: string
    projectKey: string
    canManage: boolean
}) {
    const list = useQuery(membersOptions(workspace, projectKey))
    const roles = useRoles().data?.filter((one) => one.kind === "project") ?? []
    const [adding, setAdding] = useState({ email: "", role: "member" })
    const keys = [projectKeys.members(workspace, projectKey)]
    const set = useAction(setMemberOptions(projectKey), keys)
    const remove = useAction(removeMemberOptions(projectKey), keys)
    const busy = set.isPending || remove.isPending
    // One place shows the last refusal, as when both were one request.
    const change = (body: { email: string; role?: string }, onSuccess?: () => void) => {
        remove.reset()
        set.mutate(body, { onSuccess })
    }
    const roleSelect = (label: string, value: string, onChange: (role: string) => void) => (
        <NativeSelect
            className="w-40"
            aria-label={label}
            value={value}
            disabled={busy}
            onChange={(event) => onChange(event.target.value)}
        >
            {roles.map((one) => (
                <NativeSelectOption key={one.id} value={one.id}>
                    {one.name}
                </NativeSelectOption>
            ))}
        </NativeSelect>
    )
    return (
        <div className="grid gap-6">
            <div className="rounded-xl border border-line bg-panel px-4 py-2">
                <ErrorText error={list.error} />
                <ul className="divide-y divide-line">
                    {list.data?.members.map((one) => (
                        <li key={one.email} className="flex flex-wrap items-center gap-3 py-2">
                            <span className="min-w-0 flex-1">
                                {one.name}
                                {!one.active && <span className="text-muted"> · Deactivated</span>}
                            </span>
                            {canManage ? (
                                <>
                                    {roleSelect("Role of " + one.name, one.role, (role) =>
                                        change({ email: one.email, role }),
                                    )}
                                    <Button
                                        variant="ghost"
                                        size="icon-sm"
                                        aria-label={"Remove " + one.name}
                                        title="Remove from the project"
                                        disabled={busy}
                                        onClick={() =>
                                            confirm(
                                                {
                                                    title:
                                                        "Remove " +
                                                        one.name +
                                                        " from this project?",
                                                    about: "Their work stays.",
                                                    action: "Remove",
                                                    danger: true,
                                                },
                                                () => {
                                                    set.reset()
                                                    remove.mutate(one.email)
                                                },
                                            )
                                        }
                                    >
                                        <Trash2 size={14} />
                                    </Button>
                                </>
                            ) : (
                                <span className="text-muted">{one.roleName}</span>
                            )}
                        </li>
                    ))}
                    {list.data?.bots.map((one) => (
                        <li
                            key={"bot:" + one.name}
                            className="flex flex-wrap items-center gap-3 py-2"
                        >
                            <span className="min-w-0 flex-1" title={one.description}>
                                {one.name}
                                <span className="text-muted"> · Acts for whoever asks</span>
                            </span>
                            <span className="text-muted">In every project</span>
                        </li>
                    ))}
                </ul>
            </div>
            {canManage && !!list.data?.others.length && (
                <form
                    className="grid max-w-xl gap-4"
                    aria-label="Add someone"
                    onSubmit={(event) => {
                        event.preventDefault()
                        change(adding, () => setAdding({ ...adding, email: "" }))
                    }}
                >
                    <h3 className="text-sm font-semibold">Add someone</h3>
                    <Steps
                        className=""
                        steps={[
                            {
                                title: "Choose the person",
                                children: (
                                    <NativeSelect
                                        aria-label="Person"
                                        value={adding.email}
                                        required
                                        onChange={(event) => {
                                            const email = event.target.value
                                            // A bot gets the Bot role at first.
                                            const bot = list.data.others.some(
                                                (one) => one.email === email && one.bot,
                                            )
                                            setAdding({ email, role: bot ? "bot" : adding.role })
                                        }}
                                    >
                                        <NativeSelectOption value="" disabled>
                                            Choose a person
                                        </NativeSelectOption>
                                        {list.data.others.map((one) => (
                                            <NativeSelectOption key={one.email} value={one.email}>
                                                {one.name + kindOf(one)}
                                            </NativeSelectOption>
                                        ))}
                                    </NativeSelect>
                                ),
                            },
                            {
                                title: "Choose what they may do",
                                children: (
                                    <div className="flex flex-wrap items-center gap-3">
                                        {roleSelect("Role", adding.role, (role) =>
                                            setAdding({ ...adding, role }),
                                        )}
                                        <Button type="submit" disabled={busy}>
                                            Add to project
                                        </Button>
                                    </div>
                                ),
                            },
                        ]}
                    />
                </form>
            )}
            <ErrorText error={set.error ?? remove.error} />
        </div>
    )
}
