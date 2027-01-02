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
import { PickField } from "../../../../shared/components/PickField"
import { List, Row, Section, useRoles } from "../../../settings/SettingsParts"
import { AddMember } from "./AddMember"

// The same row as the People list: two lines of text, then a role column of one width.
const roleColumn = "w-36 shrink-0"

function Placeholders({ canManage }: { canManage: boolean }) {
    return [36, 28, 44].map((width) => (
        <Row key={width}>
            <span role="status" aria-label="Loading members" className="contents">
                <Skeleton className="size-5 shrink-0 rounded-full" />
                <Skeleton className="h-3.5" style={{ width: width + "%" }} />
                <Skeleton className={"ml-auto h-ctl " + roleColumn} />
                {canManage && <Skeleton className="size-7" />}
            </span>
        </Row>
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
                <ErrorText error={list.error} />
                <List label="Members" className="@container">
                    {list.isPending && <Placeholders canManage={canManage} />}
                    {list.data?.members.map((one) => (
                        <Row key={one.id}>
                            <span className="flex min-w-0 flex-1 items-center gap-3.5">
                                <Faces people={[one]} />
                                <span className="min-w-0 flex-1">
                                    <strong className="flex max-w-full min-w-0 items-center truncate font-medium">
                                        <Name {...one} />
                                        {(one.bot || one.machine) && (
                                            <Badge className="ml-1.5">
                                                {one.bot ? "Bot" : "Machine"}
                                            </Badge>
                                        )}
                                    </strong>
                                    {/* Programs have no email to show; people's only to those who manage members. */}
                                    {(!one.active || (canManage && !one.bot && !one.machine)) && (
                                        <small className="block truncate text-xs text-ink-faint">
                                            {one.active ? one.email : "Deactivated"}
                                        </small>
                                    )}
                                </span>
                            </span>
                            {canManage ? (
                                <>
                                    <PickField
                                        label={"Role of " + one.name}
                                        className={roleColumn}
                                        disabled={busy}
                                        value={one.role}
                                        placeholder="Role"
                                        options={roles.map((role) => ({
                                            value: role.id,
                                            label: role.name,
                                        }))}
                                        onChange={(role) => {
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
                                <span className={roleColumn + " text-ink-faint"}>
                                    {one.roleName}
                                </span>
                            )}
                        </Row>
                    ))}
                    {list.data?.bots.map((one) => (
                        <Row key={"bot:" + one.name}>
                            <span className="flex min-w-0 flex-1 items-center gap-3.5">
                                <span className={faces}>
                                    <span className={programFace + " " + botFace}>
                                        <Bot aria-hidden />
                                    </span>
                                </span>
                                <span className="min-w-0 flex-1">
                                    <strong className="block truncate font-medium">
                                        {one.name}
                                    </strong>
                                    {one.description && (
                                        <small className="block truncate text-xs text-ink-faint">
                                            {one.description}
                                        </small>
                                    )}
                                </span>
                            </span>
                            <Badge>Only acts on behalf of user</Badge>
                        </Row>
                    ))}
                </List>
                <ErrorText error={set.error ?? remove.error} />
            </div>
        </Section>
    )
}
