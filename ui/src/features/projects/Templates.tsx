import type { SaveTemplateInput } from "@kam/api"

export type Template = {
    id: string
    name: string
    title: string
    priority: string
    description: string
    labelIds: string[]
}
/** A template saved (a new one without id), or without body removed. */
export type TemplateChange = { id?: string; body?: SaveTemplateInput }
