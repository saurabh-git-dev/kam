import type { LayoutItemPanelEnum, LayoutMovedItemEnum } from "@kam/api"
import { Button, Picker } from "@kam/ui"
import { ChoiceRow, Rows, SwitchRow } from "../../../settings/SettingsParts"
import type { PreferencesForm } from "./form"
import { Source } from "./Source"

const starts = [
    ["/inbox", "Inbox"],
    ["/my-work", "My work"],
    ["/projects", "Projects"],
] as const
const panels = [
    ["split", "Split"],
    ["side", "Side"],
] as const satisfies readonly (readonly [LayoutItemPanelEnum, string])[]
const moves = [
    ["follow", "Follow"],
    ["flash", "Flash"],
    ["top", "On top"],
    ["hold", "Hold"],
] as const satisfies readonly (readonly [LayoutMovedItemEnum, string])[]

/** The fields a card or row can show. */
export const cardFields = [
    ["type", "Type"],
    ["state", "Status"],
    ["priority", "Priority"],
    ["assignee", "Assignees"],
    ["labels", "Labels"],
    ["dates", "Dates"],
    ["cycle", "Cycle"],
    ["module", "Module"],
    ["parent", "Parent"],
    ["blockers", "Blocked by"],
    ["children", "Sub-items"],
    ["comments", "Comments"],
    ["attachments", "Files"],
    ["links", "Links"],
    ["development", "Code"],
] as const

/** Where things are: the start page, the item panel, boards and what cards show. */
export function LayoutFields(form: PreferencesForm) {
    const layout = form.value.layout ?? {}
    const set = (patch: typeof layout) => form.set({ layout: patch })
    const fields: string[] = layout.fields ?? cardFields.map(([id]) => id)
    return (
        <Rows>
            <ChoiceRow
                name="Start page"
                about="What opens first."
                options={starts}
                value={starts.find(([path]) => path === layout.startPage)?.[0] ?? "/projects"}
                disabled={form.disabled}
                onChange={(startPage) => set({ startPage })}
                aside={<Source form={form} path="layout.startPage" />}
            />
            <ChoiceRow
                name="Item panel"
                about="Split shares the screen with the board; side opens over it."
                options={panels}
                value={layout.itemPanel ?? "split"}
                disabled={form.disabled}
                onChange={(itemPanel) => set({ itemPanel })}
                aside={<Source form={form} path="layout.itemPanel" />}
            />
            <ChoiceRow
                name="When a change moves an item"
                options={moves}
                value={layout.movedItem ?? "flash"}
                disabled={form.disabled}
                onChange={(movedItem) => set({ movedItem })}
                aside={<Source form={form} path="layout.movedItem" />}
            />
            <SwitchRow
                name="Sub-items on boards"
                about="Show sub-items as cards of their own."
                checked={!!layout.subItems}
                disabled={form.disabled}
                onChange={(subItems) => set({ subItems })}
            />
            <div className="flex items-center justify-between gap-5 border-t px-4 py-3">
                <div className="min-w-0">
                    Cards and rows show
                    <small className="mt-px block text-xs text-ink-faint">
                        {fields.length} of {cardFields.length} fields
                    </small>
                </div>
                <div className="flex items-center gap-3">
                    <Source form={form} path="layout.fields" />
                    <Picker
                        label="Fields"
                        multiple
                        options={cardFields.map(([value, label]) => ({ value, label }))}
                        value={fields}
                        disabled={form.disabled}
                        onChange={(id) =>
                            set({
                                fields: fields.includes(id)
                                    ? fields.filter((one) => one !== id)
                                    : [...fields, id],
                            })
                        }
                        trigger={
                            <Button type="button" variant="outline">
                                Choose fields
                            </Button>
                        }
                    />
                </div>
            </div>
        </Rows>
    )
}
