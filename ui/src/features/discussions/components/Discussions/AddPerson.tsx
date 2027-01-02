import type { Member } from "@kam/api"
import { Button } from "@kam/ui"
import { UserRound } from "@kam/ui/icons"
import { useQuery } from "@tanstack/react-query"
import { useState } from "react"
import {
    addDiscussionMemberOptions,
    discussionKeys,
} from "../../../../shared/api/hooks/discussions"
import { listPeopleOptions } from "../../../../shared/api/hooks/settings"
import { useAction } from "../../../../shared/api/useAction"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { Faces } from "../../../../shared/components/People"
import { productName } from "../../../../shared/lib/product"
import { ItemPicker, personOption } from "../../../items/components/Pickers/ItemPicker"

/** Lets a person of kam read the channel who is not in it at the chat service. Nobody there is told. */
export function AddPerson({
    channel,
    members,
    service,
}: {
    channel: string
    members: Member[]
    service: string
}) {
    const people = useQuery(listPeopleOptions())
    const [id, setID] = useState("")
    const add = useAction(addDiscussionMemberOptions(channel), [discussionKeys.all], () =>
        setID(""),
    )
    const here = new Set(members.map((one) => one.personId))
    const others = (people.data ?? []).filter((one) => !here.has(one.id))
    const person = others.find((one) => one.id === id)
    return (
        <div className="grid gap-2 text-sm">
            <div className="flex items-center gap-2">
                <div className="min-w-0 flex-1">
                    <ItemPicker
                        title="Add a person"
                        name="person"
                        fieldId="discussion-member"
                        search
                        options={others.map((one) => personOption(one, one.id === id))}
                        onChoose={setID}
                        busy={add.isPending || people.isPending}
                        disabled={add.isPending}
                    >
                        {person ? <Faces people={[person]} /> : <UserRound size={14} />}
                        <span className={person ? "truncate" : "text-ink-faint"}>
                            {person?.name ?? "Add a person"}
                        </span>
                    </ItemPicker>
                </div>
                <Button
                    size="sm"
                    disabled={!person || add.isPending}
                    onClick={() => add.mutate(id)}
                >
                    Add
                </Button>
            </div>
            {person && (
                <p className="text-xs text-ink-faint">
                    {person.name} is not in this channel in {service}. They will read its messages
                    in {productName}, the earlier ones too. Nobody in {service} is told.
                </p>
            )}
            <ErrorText error={people.error ?? add.error} className="text-sm text-bad" />
        </div>
    )
}
