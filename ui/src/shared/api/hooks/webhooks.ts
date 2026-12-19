// The webhooks of the signed-in person and their deliveries, on the generated client (ATL-225).
import { WebhooksApi, type WebhookChange } from "@kam/api"
import { mutationOptions, queryOptions } from "@tanstack/react-query"
import { configuration } from "../client"

export const webhooksApi = /* @__PURE__ */ new WebhooksApi(configuration)

export const webhookKeys = {
    all: ["webhooks"] as const,
    list: () => [...webhookKeys.all, "list"] as const,
    deliveries: (webhook: string) => [...webhookKeys.all, webhook, "deliveries"] as const,
}

export const listWebhooksOptions = () =>
    queryOptions({
        queryKey: webhookKeys.list(),
        queryFn: async ({ signal }) => (await webhooksApi.listWebhooks({ signal })).items,
    })

export const webhookDeliveriesOptions = (webhook: string) =>
    queryOptions({
        queryKey: webhookKeys.deliveries(webhook),
        queryFn: async ({ signal }) =>
            (await webhooksApi.webhookDeliveries({ webhook }, { signal })).items,
    })

export const addWebhookOptions = () =>
    mutationOptions({ mutationFn: (body: WebhookChange) => webhooksApi.addWebhook({ body }) })

export const changeWebhookOptions = () =>
    mutationOptions({
        mutationFn: ({ webhook, body }: { webhook: string; body: WebhookChange }) =>
            webhooksApi.changeWebhook({ webhook, body }),
    })

export const renewWebhookSecretOptions = () =>
    mutationOptions({
        mutationFn: (webhook: string) => webhooksApi.renewWebhookSecret({ webhook }),
    })

export const removeWebhookOptions = () =>
    mutationOptions({ mutationFn: (webhook: string) => webhooksApi.removeWebhook({ webhook }) })

export const stopWebhookOptions = () =>
    mutationOptions({ mutationFn: (webhook: string) => webhooksApi.stopWebhook({ webhook }) })

export const testWebhookOptions = () =>
    mutationOptions({ mutationFn: (webhook: string) => webhooksApi.testWebhook({ webhook }) })

export const repeatWebhookDeliveryOptions = () =>
    mutationOptions({
        mutationFn: ({ webhook, delivery }: { webhook: string; delivery: string }) =>
            webhooksApi.repeatWebhookDelivery({ webhook, delivery }),
    })
