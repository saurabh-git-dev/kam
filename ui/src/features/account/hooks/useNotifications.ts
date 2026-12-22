import type { NotificationPreferencesAnswer } from "@kam/api"
import { useState } from "react"
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import {
    channelsOptions,
    inboxKeys,
    notificationPreferencesOptions,
    setNotificationPlaceOptions,
} from "../../../shared/api/hooks/inbox"
import { slackApi } from "../../../shared/api/hooks/slack"
import { Refused } from "../../../shared/lib/request"
import { useDelivery } from "../../integrations/Integrations"
import { useSlackAccount } from "../../integrations/SlackPersonalAccount"
import { useProjects } from "../../projects/useProjects"
import type { ChannelInfo, Provider } from "../notificationRules"

export type Tab = Provider | "open"

function slackProblem(problem: unknown) {
    const code = problem instanceof Refused ? problem.status : 0
    if (code === 409)
        return Error(
            "Slack is no longer linked or direct messages are paused. Check your connected accounts.",
            { cause: problem },
        )
    if (code === 410)
        return Error(
            "Slack could not reach your account. Unlink it in your connected accounts and link it again.",
            { cause: problem },
        )
    if (code === 424)
        return Error("Ask an admin to update and reinstall the Slack app.", { cause: problem })
    return problem
}

export function useNotifications(workspace: string) {
    const settings = useQuery(notificationPreferencesOptions(workspace))
    const projectList = useProjects(workspace)
    const { status } = useSlackAccount(workspace)
    const delivery = useDelivery(workspace)
    const channelList = useQuery(channelsOptions(workspace))
    const [tab, setTab] = useState<Tab>("inbox")
    const client = useQueryClient()
    const key = inboxKeys.notificationPreferences(workspace)
    const save = useMutation({
        ...setNotificationPlaceOptions(),
        onMutate: ({ provider, place }) =>
            client.setQueryData<NotificationPreferencesAnswer>(
                key,
                (old) =>
                    old && {
                        ...old,
                        places: old.places.map((p) => {
                            if (p.provider !== provider) return p
                            if (place) return { ...p, ...place, customized: true }
                            return { ...p, rules: p.defaultRules, customized: false }
                        }),
                    },
            ),
        onError: () => client.invalidateQueries({ queryKey: key }),
    })
    const slackTest = useMutation({
        mutationFn: async () => {
            try {
                await slackApi.testNotification()
            } catch (problem) {
                if (problem instanceof Refused && problem.status === 409) await status.refetch()
                throw slackProblem(problem)
            }
        },
    })
    const account = status.data
    const push = delivery.data?.settings
    // A channel shows when it is on and set up in the workspace; the inbox always is.
    const channels: ChannelInfo[] = (channelList.data ?? []).filter(
        (one) => one.alwaysOn || (one.enabled && one.ready),
    )
    const setup: Record<Provider, string | undefined> = {}
    if (account && !account.available) setup.slack = "Slack is unavailable in this workspace."
    else if (account && !account.memberId) setup.slack = "Link Slack to get these messages."
    else if (account && !account.notifications)
        setup.slack = "Direct messages are paused in your connected accounts."
    if (push && !push.registered) setup.web = "Turn it on for this browser below."
    const projects: [string, string][] = (projectList.data ?? [])
        .filter((p) => !p.archivedAt)
        .map((p) => [p.id, p.key + " · " + p.name])
    return {
        settings,
        channels,
        channelsError: channelList.error,
        account,
        slackStatus: status,
        setup,
        projects,
        tab,
        setTab,
        save,
        slackTest,
    }
}

export type NotificationsState = ReturnType<typeof useNotifications>
