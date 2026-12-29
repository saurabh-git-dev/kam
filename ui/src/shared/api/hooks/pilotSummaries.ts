// Pilot's summaries of an item or a project. Each is the person's own chat, which Continue in chat opens.
import {
    type ItemSummaryAnswer,
    type NoItemSummary,
    type NoProjectSummary,
    type ProjectSummaryAnswer,
} from "@kam/api"
import { mutationOptions, queryOptions } from "@tanstack/react-query"
import { inParts, slow } from "../client"
import { pilotApi } from "./pilot"
import { pilotKeys } from "./pilotKeys"

type ItemSummary =
    | ItemSummaryAnswer
    | (NoItemSummary & { createdAt?: undefined; changed?: undefined; session?: undefined })

export const itemSummaryOptions = (workspace: string, key: string, item: string, version: string) =>
    queryOptions({
        queryKey: [...pilotKeys.itemSummary(workspace, key, item), version],
        queryFn: async ({ signal }): Promise<ItemSummary> =>
            pilotApi.itemSummary({ key, item }, slow(signal)),
    })

export const refreshItemSummaryOptions = (key: string, item: string) =>
    mutationOptions({
        mutationFn: async (again: boolean): Promise<ItemSummary> =>
            pilotApi.refreshItemSummary({ key, item, body: { again } }, inParts()),
    })

type ProjectSummary =
    | ProjectSummaryAnswer
    | (NoProjectSummary & { createdAt?: undefined; changed?: undefined; session?: undefined })

export const projectSummaryOptions = (workspace: string, key: string) =>
    queryOptions({
        queryKey: pilotKeys.projectSummary(workspace, key),
        queryFn: async ({ signal }): Promise<ProjectSummary> =>
            pilotApi.projectSummary({ key }, slow(signal)),
    })

export const refreshProjectSummaryOptions = (key: string) =>
    mutationOptions({
        mutationFn: async (again: boolean): Promise<ProjectSummary> =>
            pilotApi.refreshProjectSummary({ key, body: { again } }, slow()),
    })
