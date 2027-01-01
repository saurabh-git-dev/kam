import type { ChannelDetails } from "@kam/api"
import { Button, DialogTitle } from "@kam/ui"
import { useState, type FormEvent } from "react"
import { conversationService } from "../../../../providers/registry"
import { discussionKeys, setDiscussionSyncOptions } from "../../../../shared/api/hooks/discussions"
import { useAction } from "../../../../shared/api/useAction"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { Popup } from "../../../settings/SettingsParts"
import { SyncFields, syncInput, type SyncChoice } from "./SyncFields"

function Form({ channel, close }: { channel: ChannelDetails; close: () => void }) {
    const [choice, setChoice] = useState<SyncChoice>({
        // An archived channel opens this to turn sync on again.
        sync: channel.archived && channel.sync === "off" ? "thread" : channel.sync,
        keepDays: channel.keepDays ? String(channel.keepDays) : "",
        keepFiles: channel.keepFiles,
        importDays: "",
    })
    const save = useAction(setDiscussionSyncOptions(channel.id), [discussionKeys.all], close)
    const submit = (event: FormEvent) => {
        event.preventDefault()
        save.mutate(syncInput(choice))
    }
    return (
        <form aria-label="Channel settings" onSubmit={submit}>
            <DialogTitle>{channel.archived ? "Turn sync on" : "Channel settings"}</DialogTitle>
            <SyncFields
                choice={choice}
                stored={channel.messages > 0}
                service={conversationService(channel.source)?.name ?? "The chat service"}
                disabled={save.isPending}
                onChange={setChoice}
            />
            {/* A refusal, such as the app not being in the channel, shows here and the dialog stays open. */}
            <ErrorText error={save.error} className="text-sm text-destructive" />
            <footer>
                <Button variant="outline" type="button" onClick={close}>
                    Cancel
                </Button>
                <Button type="submit" disabled={save.isPending}>
                    {channel.archived ? "Turn sync on" : "Save"}
                </Button>
            </footer>
        </form>
    )
}

/** What kam keeps of the channel, for who manages discussions. It also brings an archived channel back. */
export function ChannelSettings({
    channel,
    close,
}: {
    channel: ChannelDetails | undefined
    close: () => void
}) {
    return (
        <Popup value={channel} onClose={close}>
            {(shown) => <Form channel={shown} close={close} />}
        </Popup>
    )
}
