import type { ChannelDetails } from "@kam/api"
import {
    Alert,
    AlertDescription,
    Button,
    DialogBody,
    DialogFooter,
    DialogHeader,
    DialogTitle,
} from "@kam/ui"
import { useState, type FormEvent } from "react"
import { discussionKeys, setDiscussionSyncOptions } from "../../../../shared/api/hooks/discussions"
import { useAction } from "../../../../shared/api/useAction"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { productName } from "../../../../shared/lib/product"
import { Popup } from "../../../settings/SettingsParts"
import { SyncFields, syncInput, type SyncChoice } from "./SyncFields"

/** What turning sync off means for the threads that are linked to work items now. */
function threadsLeft(threads: number) {
    const count = threads === 1 ? "1 linked thread" : threads + " linked threads"
    return `${count} will no longer get new messages in ${productName}. Updates of work items are still posted in the channel.`
}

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
        <form aria-label="Channel settings" onSubmit={submit} className="contents">
            <DialogHeader>
                <DialogTitle>{channel.archived ? "Turn sync on" : "Channel settings"}</DialogTitle>
            </DialogHeader>
            <DialogBody className="gap-3">
                <SyncFields
                    choice={choice}
                    stored={channel.messages > 0}
                    disabled={save.isPending}
                    onChange={setChoice}
                />
                {channel.sync !== "off" && choice.sync === "off" && channel.syncedThreads > 0 && (
                    <Alert>
                        <AlertDescription>{threadsLeft(channel.syncedThreads)}</AlertDescription>
                    </Alert>
                )}
                {/* A refusal, such as the app not being in the channel, shows here and the dialog stays open. */}
                <ErrorText error={save.error} className="text-sm text-destructive" />
            </DialogBody>
            <DialogFooter>
                <Button variant="outline" type="button" onClick={close}>
                    Cancel
                </Button>
                <Button type="submit" disabled={save.isPending}>
                    {channel.archived ? "Turn sync on" : "Save"}
                </Button>
            </DialogFooter>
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
