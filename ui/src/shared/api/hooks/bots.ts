// The bots of kam (ATL-283): what their descriptions in code say, and whether an admin has each on.
import { BotsApi, type SetBotInput } from "@kam/api"
import { mutationOptions, queryOptions } from "@tanstack/react-query"
import { configuration } from "../client"

export const botsApi = /* @__PURE__ */ new BotsApi(configuration)

export const botKeys = { list: ["bots"] as const }

export const listBotsOptions = () =>
    queryOptions({
        queryKey: botKeys.list,
        queryFn: async ({ signal }) => (await botsApi.listBots({ signal })).items,
    })

export const setBotOptions = () =>
    mutationOptions({
        mutationFn: ({ bot, body }: { bot: string; body: SetBotInput }) =>
            botsApi.setBot({ bot, body }),
    })
