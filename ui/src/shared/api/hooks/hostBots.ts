// The built-in bots of the code hosts whose integration is on (ATL-226), on the generated client.
import { CodehostsApi, type SetHostBotInput } from "@kam/api"
import { mutationOptions, queryOptions } from "@tanstack/react-query"
import { configuration } from "../client"

export const codeHostsApi = /* @__PURE__ */ new CodehostsApi(configuration)

export const hostBotKeys = { list: ["host-bots"] as const }

export const listHostBotsOptions = () =>
    queryOptions({
        queryKey: hostBotKeys.list,
        queryFn: async ({ signal }) => (await codeHostsApi.listHostBots({ signal })).items,
    })

export const setHostBotOptions = () =>
    mutationOptions({
        mutationFn: ({ host, body }: { host: string; body: SetHostBotInput }) =>
            codeHostsApi.setHostBot({ host, body }),
    })
