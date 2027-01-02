import { Button } from "@kam/ui"
import { MessageSquare } from "@kam/ui/icons"
import { conversationServices } from "../../../../providers/registry"
import { AppLink } from "../../../../shared/components/AppLink"
import { can } from "../../../../shared/lib/me"
import { productName } from "../../../../shared/lib/product"
import { Steps } from "../../../settings/SettingsParts"
import type { DiscussionsPage } from "../../hooks/useDiscussions"

/** What shows while the person reads no channel: what is missing, as steps for whoever can do them. */
export function NoChannels({ page, add }: { page: DiscussionsPage; add: () => void }) {
    const { me, manages, connected, channels } = page
    const service = connected[0]?.name ?? "the chat service"
    if (!connected.length && !channels.length)
        return (
            <div className="grid justify-items-center gap-3 p-12 text-center">
                <MessageSquare aria-hidden />
                <h2 className="text-[17px]">No chat service is connected.</h2>
                <p className="max-w-md text-sm text-ink-faint">
                    {productName} keeps the messages of the channels you choose, for the members of
                    each channel to read beside their work.
                </p>
                {can(me, "integrations.manage") &&
                    conversationServices.map((one) => (
                        <Button
                            key={one.kind}
                            render={<AppLink href={"/settings/integrations/" + one.kind} />}
                        >
                            Set up {one.name}
                        </Button>
                    ))}
            </div>
        )
    return (
        <div className="mx-auto grid max-w-xl content-start gap-4 p-6 text-sm sm:p-10">
            {manages && !channels.length ? (
                <>
                    <h2 className="text-lg font-semibold">Keep a first channel</h2>
                    <Steps
                        label="Keep a first channel"
                        steps={[
                            {
                                title: `Invite ${productName}'s app to the channel in ${service}`,
                                about: "It reads only the channels it was invited to.",
                            },
                            {
                                title: "Add the channel here",
                                about: "You choose what is kept of it: the whole channel, or only the threads linked to work items.",
                                children: (
                                    <Button size="sm" className="w-fit" onClick={add}>
                                        Add a channel
                                    </Button>
                                ),
                            },
                        ]}
                    />
                </>
            ) : (
                <>
                    <h2 className="text-lg font-semibold">You are in no channel here</h2>
                    <p className="text-ink-faint">
                        A channel is read by its members only.
                        {manages && " The channels you manage are under More."}
                    </p>
                    <Steps
                        label="Read a channel"
                        steps={[
                            {
                                title: `Link your ${service} account`,
                                about: `${productName} then knows which channels you are in.`,
                                done: page.list.data?.accountLinked,
                                children: !page.list.data?.accountLinked && (
                                    <Button
                                        size="sm"
                                        variant="outline"
                                        className="w-fit"
                                        render={
                                            <AppLink href="/settings/connections?tab=accounts" />
                                        }
                                    >
                                        Linked accounts
                                    </Button>
                                ),
                            },
                            {
                                title: `Join a channel in ${service}, or ask to be added here`,
                                about: "Someone who manages discussions can add you to a channel without your joining it there.",
                            },
                        ]}
                    />
                </>
            )}
        </div>
    )
}
