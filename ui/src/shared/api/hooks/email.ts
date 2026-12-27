// The outgoing email of this kam: its settings by kind of mail, and a test message.
import { type RemoveEmailInput, type SaveEmailInput, type TestEmailInput } from "@kam/api"
import { mutationOptions, queryOptions } from "@tanstack/react-query"
import { settingsApi, settingsKeys } from "./settings"

export const showEmailOptions = () =>
    queryOptions({
        queryKey: settingsKeys.of("/email"),
        queryFn: ({ signal }) => settingsApi.showEmail({ signal }),
    })

export const testEmailOptions = () =>
    mutationOptions({ mutationFn: (body: TestEmailInput) => settingsApi.testEmail({ body }) })

export const saveEmailOptions = () =>
    mutationOptions({ mutationFn: (body: SaveEmailInput) => settingsApi.saveEmail({ body }) })

export const removeEmailOptions = () =>
    mutationOptions({ mutationFn: (body: RemoveEmailInput) => settingsApi.removeEmail({ body }) })
