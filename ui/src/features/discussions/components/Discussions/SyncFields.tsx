import type { SyncInput } from "@kam/api"
import { Switch, ToggleGroup, ToggleGroupItem } from "@kam/ui"
import { productName } from "../../../../shared/lib/product"
import { Picker } from "../../../settings/components/PilotSettings/Picker"

export type Sync = SyncInput["sync"]

/** What someone chose for a channel. Days are kept as text, as the lists give them; "" keeps always or brings none. */
export type SyncChoice = { sync: Sync; keepDays: string; keepFiles: boolean; importDays: string }

const days = ["30", "90", "180", "365"].map((value) => ({ value, label: value + " days" }))
const keepChoices = [{ value: "", label: "Always" }, ...days]
const importChoices = [{ value: "", label: "None" }, ...days]

export const syncInput = (choice: SyncChoice): SyncInput => ({
    sync: choice.sync,
    keepDays: choice.keepDays ? Number(choice.keepDays) : null,
    keepFiles: choice.keepFiles,
    importDays: choice.sync === "channel" && choice.importDays ? Number(choice.importDays) : 0,
})

/** What kam keeps of a channel, for its settings and for adding one. stored: the channel has messages already. */
export function SyncFields({
    choice,
    stored,
    service,
    disabled,
    onChange,
}: {
    choice: SyncChoice
    stored: boolean
    service: string
    disabled: boolean
    onChange: (next: SyncChoice) => void
}) {
    return (
        <>
            <fieldset disabled={disabled}>
                <legend>Keep in {productName}</legend>
                <ToggleGroup
                    variant="outline"
                    size="sm"
                    aria-label={"Keep in " + productName}
                    value={[choice.sync]}
                    onValueChange={([sync]) => sync && onChange({ ...choice, sync: sync as Sync })}
                >
                    <ToggleGroupItem value="off">Off</ToggleGroupItem>
                    <ToggleGroupItem value="thread">Linked threads</ToggleGroupItem>
                    <ToggleGroupItem value="channel">Whole channel</ToggleGroupItem>
                </ToggleGroup>
                <small>
                    {choice.sync === "channel"
                        ? `Every message of the channel is kept from now on. ${service} posts a notice in the channel that says so.`
                        : choice.sync === "thread"
                          ? "Only the threads that are linked to a work item."
                          : "No new message is kept. What is kept already stays."}
                </small>
            </fieldset>
            {(choice.sync !== "off" || stored) && (
                <div className="flex items-center justify-between gap-3 text-sm">
                    Keep messages for
                    <Picker
                        label="Keep messages for"
                        value={choice.keepDays}
                        items={keepChoices}
                        disabled={disabled}
                        onChange={(keepDays) => onChange({ ...choice, keepDays })}
                    />
                </div>
            )}
            {choice.sync !== "off" && (
                <label className="flex items-center justify-between gap-3 text-sm font-normal">
                    <span>
                        Keep files
                        <small className="block text-xs text-muted">
                            {choice.keepFiles
                                ? "Files of new messages are kept with them, for the members of the channel."
                                : "Files of new messages are only named. Files kept already stay."}
                        </small>
                    </span>
                    <Switch
                        aria-label="Keep files"
                        checked={choice.keepFiles}
                        disabled={disabled}
                        onCheckedChange={(keepFiles) => onChange({ ...choice, keepFiles })}
                    />
                </label>
            )}
            {choice.sync === "channel" && (
                <div className="flex items-center justify-between gap-3 text-sm">
                    Bring in earlier messages
                    <Picker
                        label="Bring in earlier messages"
                        value={choice.importDays}
                        items={importChoices}
                        disabled={disabled}
                        onChange={(importDays) => onChange({ ...choice, importDays })}
                    />
                </div>
            )}
            {choice.sync === "channel" && stored && choice.importDays && (
                <small className="text-xs text-muted">
                    The messages of that period are read again, also those that are here already:
                    their text is brought up to date, and missing files are fetched.
                </small>
            )}
        </>
    )
}
