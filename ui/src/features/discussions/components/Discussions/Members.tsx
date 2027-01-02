import type { ChannelDetails, Member } from "@kam/api"
import { Button, DialogBody, DialogFooter, DialogHeader, DialogTitle } from "@kam/ui"
import { X } from "@kam/ui/icons"
import { useQuery } from "@tanstack/react-query"
import { conversationService } from "../../../../providers/registry"
import {
    discussionKeys,
    listDiscussionMembersOptions,
    removeDiscussionMemberOptions,
} from "../../../../shared/api/hooks/discussions"
import { useAction } from "../../../../shared/api/useAction"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { Badge, Faces, Name } from "../../../../shared/components/People"
import { confirm } from "../../../../shared/lib/confirm"
import { dayOnly } from "../../../../shared/lib/dates"
import { productName } from "../../../../shared/lib/product"
import { IconAction, List, Listed, Popup, Row, RowText } from "../../../settings/SettingsParts"
import { AddPerson } from "./AddPerson"

/** How someone came to read the channel. */
function origin(member: Member, service: string) {
    const added =
        member.addedId != null &&
        `Added in ${productName}` +
            (member.addedBy ? " by " + member.addedBy : "") +
            (member.addedAt ? ", " + dayOnly(member.addedAt) : "")
    return [member.fromProvider && "From " + service, added].filter(Boolean).join(" · ")
}

function Rows({
    channel,
    manages,
    close,
}: {
    channel: ChannelDetails
    manages: boolean
    close: () => void
}) {
    const service = conversationService(channel.source)?.name ?? "the chat service"
    const members = useQuery(listDiscussionMembersOptions(channel.id))
    const remove = useAction(removeDiscussionMemberOptions(channel.id), [discussionKeys.all])
    const ask = (member: Member) =>
        confirm(
            {
                title: `Remove ${member.name} from ${channel.name}?`,
                about: member.fromProvider
                    ? `They stay a member in ${service}, so they still read the channel.`
                    : `They can no longer read this channel in ${productName}.`,
                action: "Remove",
                danger: true,
            },
            () => remove.mutate(member.addedId!),
        )
    return (
        <>
            <DialogHeader>
                <DialogTitle>Members of {channel.name}</DialogTitle>
            </DialogHeader>
            <DialogBody className="gap-3">
                {channel.membersStale && (
                    <p className="text-sm text-warn">
                        {service} has not confirmed its member list for a day. Until it does, only
                        people added in {productName} read this channel.
                    </p>
                )}
                <Listed
                    list={members}
                    empty={members.data?.length === 0 && "Nobody is in this channel."}
                >
                    {(rows) => (
                        <List label="Members">
                            {rows.map((member, i) => (
                                <Row key={i}>
                                    <Faces
                                        people={[
                                            { id: member.personId ?? undefined, name: member.name },
                                        ]}
                                    />
                                    <RowText
                                        title={
                                            <span className="flex items-center gap-1.5">
                                                <Name
                                                    id={member.personId ?? undefined}
                                                    name={member.name}
                                                />
                                                {member.kind !== "person" && <Badge>App</Badge>}
                                                {member.kind === "person" && !member.personId && (
                                                    <Badge>No {productName} account</Badge>
                                                )}
                                            </span>
                                        }
                                        about={origin(member, service)}
                                    />
                                    {manages && member.addedId != null && (
                                        <IconAction
                                            label={"Remove " + member.name}
                                            disabled={remove.isPending}
                                            onClick={() => ask(member)}
                                        >
                                            <X />
                                        </IconAction>
                                    )}
                                </Row>
                            ))}
                        </List>
                    )}
                </Listed>
                <ErrorText error={remove.error} className="text-sm text-bad" />
                {manages && members.data && (
                    <AddPerson channel={channel.id} members={members.data} service={service} />
                )}
            </DialogBody>
            <DialogFooter>
                <Button variant="outline" onClick={close}>
                    Close
                </Button>
            </DialogFooter>
        </>
    )
}

/** Who reads the channel, for each of them. Who manages discussions adds and removes people of kam. */
export function Members({
    channel,
    manages,
    close,
}: {
    channel: ChannelDetails | undefined
    manages: boolean
    close: () => void
}) {
    return (
        <Popup value={channel} onClose={close}>
            {(shown) => <Rows channel={shown} manages={manages} close={close} />}
        </Popup>
    )
}
