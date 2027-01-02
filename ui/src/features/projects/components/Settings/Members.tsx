import { Button, Skeleton } from "@kam/ui"
import { Bot, Trash2 } from "@kam/ui/icons"
import { useQuery } from "@tanstack/react-query"
import {
    membersOptions,
    projectKeys,
    removeMemberOptions,
    setMemberOptions,
} from "../../../../shared/api/hooks/projects"
import { useAction } from "../../../../shared/api/useAction"
import { ErrorText } from "../../../../shared/components/ErrorText"
import {
    Badge,
    botFace,
    Faces,
    faces,
    Name,
    programFace,
} from "../../../../shared/components/People"
import { confirm } from "../../../../shared/lib/confirm"
import { Section, useRoles } from "../../../settings/SettingsParts"
import { AddMember } from "./AddMember"
import { RolePicker } from "./RolePicker"

const row = "flex min-h-10 items-center gap-2.5 py-1.5"

function Placeholders({ canManage }: { canManage: boolean }) {
    return [36, 28, 44].map((width) => (
        <li key={width} role="status" aria-label="Loading members" className={row}>
            <Skeleton className="size-5 shrink-0 rounded-full" />
            <Skeleton className="h-3.5" style={{ width: width + "%" }} />
            <Skeleton className="ml-auto h-6 w-20" />
            {canManage && <Skeleton className="size-7 max-md:size-9" />}
        </li>
    ))
}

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
    const keys = [projectKeys.members(workspace, projectKey)]
    const set = useAction(setMemberOptions(projectKey), keys)
    const remove = useAction(removeMemberOptions(projectKey), keys)
    const busy = set.isPending || remove.isPending
    const others = list.data?.others ?? []
    const removeOne = (one: { email: string; name: string }) =>
        confirm(
            {
                title: "Remove " + one.name + " from this project?",
                about: "Their work stays.",
                action: "Remove",
                danger: true,
            },
            () => {
                set.reset()
                remove.mutate(one.email)
            },
        )
    return (
        <Section
            title="Members"
            about="Who can open this project, and what they may do in it."
            action={
                canManage &&
                others.length > 0 && (
                    <AddMember
                        workspace={workspace}
                        projectKey={projectKey}
                        others={others}
                        roles={roles}
                    />
                )
            }
        >
            <div className="grid gap-3">
                <div className="rounded-xl border border-line bg-panel px-4 py-1">
                    <ErrorText error={list.error} />
                    <ul className="@container divide-y divide-line text-sm">
                        {list.isPending && <Placeholders canManage={canManage} />}
                        {list.data?.members.map((one) => (
                            <li key={one.id} className={row}>
                                <Faces people={[one]} />
                                {/* In a narrow list the email goes under the name. */}
                                <span className="flex min-w-0 flex-1 items-center gap-x-2 @max-xl:flex-col @max-xl:items-start">
                                    <span className="flex max-w-full min-w-0 items-center truncate">
                                        <Name {...one} />
                                        {(one.bot || one.machine) && (
                                            <Badge className="ml-1.5">
                                                {one.bot ? "Bot" : "Machine"}
                                            </Badge>
                                        )}
                                    </span>
                                    {/* Programs have no email to show; people's only to those who manage members. */}
                                    {(!one.active || (canManage && !one.bot && !one.machine)) && (
                                        <span className="max-w-full truncate text-xs text-ink-faint">
                                            {one.active ? one.email : "Deactivated"}
                                        </span>
                                    )}
                                </span>
                                {canManage ? (
                                    <>
                                        <RolePicker
                                            title={"Role of " + one.name}
                                            roles={roles}
                                            value={one.role}
                                            busy={busy}
                                            onChoose={(role) => {
                                                remove.reset()
                                                set.mutate({ email: one.email, role })
                                            }}
                                        />
                                        <Button
                                            variant="ghost"
                                            size="icon-sm"
                                            aria-label={"Remove " + one.name}
                                            title="Remove from the project"
                                            disabled={busy}
                                            onClick={() => removeOne(one)}
                                        >
                                            <Trash2 size={14} />
                                        </Button>
                                    </>
                                ) : (
                                    <span className="text-ink-faint">{one.roleName}</span>
                                )}
                            </li>
                        ))}
                        {list.data?.bots.map((one) => (
                            <li key={"bot:" + one.name} className={row}>
                                <span className={faces}>
                                    <span className={programFace + " " + botFace}>
                                        <Bot aria-hidden />
                                    </span>
                                </span>
                                <span className="min-w-0 flex-1 truncate" title={one.description}>
                                    {one.name}
                                </span>
                                <Badge>Only acts on behalf of user</Badge>
                            </li>
                        ))}
                    </ul>
                </div>
                <ErrorText error={set.error ?? remove.error} />
            </div>
        </Section>
    )
}
