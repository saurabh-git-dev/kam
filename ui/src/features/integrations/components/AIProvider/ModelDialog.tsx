import type { BuiltinTool, Model, ModelInput, PriceTier, ReadableFiles } from "@kam/api"
import { useState } from "react"
import {
    Button,
    DialogBody,
    DialogFooter,
    DialogHeader,
    DialogTitle,
    ToggleGroup,
    ToggleGroupItem,
} from "@kam/ui"
import { addModelOptions, changeModelOptions } from "../../../../shared/api/hooks/ai"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { productName } from "../../../../shared/lib/product"
import { usePilotSettingsSave } from "../../../settings/hooks/usePilotSettingsSave"
import { Fields, More, Popup, SwitchRow } from "../../../settings/SettingsParts"
import { Switches } from "../../../settings/components/Kit/Lists"
import type { AIProviderPage } from "../../../settings/components/PilotSettings/providers"
import { BuiltinTools } from "./BuiltinTools"
import { imageTypes, noPrice, pdfTypes, priced, readsAny, withReads } from "./model"
import { PriceTiers } from "./PriceTiers"

const levels = ["none", "minimal", "low", "medium", "high", "xhigh", "max"] as const

type Level = (typeof levels)[number]

const numbers = [
    ["contextWindow", "Context window", "tokens"],
    ["maxInputTokens", "Longest prompt", "tokens"],
    ["maxOutputTokens", "Longest answer", "tokens"],
    // Empty is 60% of the window, at most 200,000.
    ["compactAt", "Summarise a chat at", "tokens"],
    ["inputPrice", "Input price", "$ per million"],
    ["outputPrice", "Output price", "$ per million"],
    ["cacheReadPrice", "Cache read price", "$ per million"],
    ["cacheWritePrice", "Cache write price", "$ per million"],
] as const

type NumberField = (typeof numbers)[number][0]

const text = (value?: number | null) => (value == null ? "" : String(value))

export function ModelDialog({
    about,
    value,
    onClose,
}: {
    about: AIProviderPage
    value: { model?: Model } | null
    onClose: () => void
}) {
    return (
        <Popup value={value} wide onClose={onClose}>
            {({ model }) => <ModelForm about={about} model={model} onDone={onClose} />}
        </Popup>
    )
}

function ModelForm({
    about,
    model,
    onDone,
}: {
    about: AIProviderPage
    model?: Model
    onDone: () => void
}) {
    const [id, setID] = useState("")
    const [name, setName] = useState(model?.name ?? "")
    const [values, setValues] = useState(
        Object.fromEntries(numbers.map(([field]) => [field, text(model?.[field])])) as Record<
            NumberField,
            string
        >,
    )
    const [effort, setEffort] = useState<Level[]>(model?.effortLevels ?? [])
    const [tools, setTools] = useState(model?.tools ?? true)
    // Null is not known, and stays so until one of its switches is pressed.
    const [reads, setReads] = useState<ReadableFiles[] | null>(model ? model.reads : [])
    const [tiers, setTiers] = useState<PriceTier[]>(model?.priceTiers ?? [])
    // Null is not known, and stays so until the tools are changed.
    const [builtin, setBuiltin] = useState<BuiltinTool[] | null>(
        model ? (model.builtinTools ?? null) : [],
    )
    const [enabled, setEnabled] = useState(model?.enabled ?? false)
    const add = usePilotSettingsSave(addModelOptions(about.id), onDone)
    const change = usePilotSettingsSave(changeModelOptions(about.id), onDone)
    const read = (field: NumberField) =>
        values[field].trim() === "" ? undefined : Number(values[field])
    const canBeOn = priced({ inputPrice: read("inputPrice"), outputPrice: read("outputPrice") })
    return (
        <form
            onSubmit={(event) => {
                event.preventDefault()
                const body: ModelInput = {
                    name: name.trim(),
                    ...Object.fromEntries(numbers.map(([field]) => [field, read(field)])),
                    effortLevels: effort,
                    tools,
                    reads: reads ?? undefined,
                    priceTiers: tiers,
                    builtinTools: builtin ?? undefined,
                    // Taking a price away turns the model off.
                    enabled: enabled && canBeOn,
                }
                if (model) change.mutate({ model: model.id, body })
                else add.mutate({ ...body, model: id.trim() })
            }}
            className="contents"
        >
            <DialogHeader>
                <DialogTitle>
                    {model
                        ? "Change " + (model.name || model.model)
                        : "Add a model of " + about.label}
                </DialogTitle>
            </DialogHeader>
            <DialogBody className="gap-3">
                <Fields>
                    {model ? (
                        <p className="text-ink-faint">
                            {about.label} knows it as <code>{model.model}</code>.
                        </p>
                    ) : (
                        <label>
                            Name at {about.label}
                            <input
                                required
                                maxLength={200}
                                value={id}
                                onChange={(event) => setID(event.target.value)}
                            />
                            <small>
                                Exactly as the provider names it, such as claude-opus-5-5. It cannot
                                change later.
                            </small>
                        </label>
                    )}
                    <label>
                        Name shown in {productName}
                        <input
                            maxLength={200}
                            value={name}
                            onChange={(event) => setName(event.target.value)}
                        />
                    </label>
                    <div className="grid gap-3 sm:grid-cols-2">
                        {numbers.map(([field, label, unit]) => (
                            <label key={field}>
                                {label}
                                <input
                                    type="number"
                                    min={0}
                                    step="any"
                                    value={values[field]}
                                    placeholder={unit}
                                    onChange={(event) =>
                                        setValues({ ...values, [field]: event.target.value })
                                    }
                                />
                            </label>
                        ))}
                    </div>
                    <fieldset>
                        <legend>Effort levels</legend>
                        <small>
                            How hard the model may think. None chosen means it has no levels.
                        </small>
                        <ToggleGroup
                            multiple
                            variant="outline"
                            size="sm"
                            value={effort}
                            onValueChange={(value) => setEffort(value as Level[])}
                            className="flex-wrap"
                        >
                            {levels.map((one) => (
                                <ToggleGroupItem key={one} value={one}>
                                    {one}
                                </ToggleGroupItem>
                            ))}
                        </ToggleGroup>
                    </fieldset>
                    <Switches>
                        <SwitchRow
                            name="Tools"
                            about="It can look things up, which Pilot's chats need."
                            checked={tools}
                            onChange={setTools}
                        />
                        <SwitchRow
                            name="Reads images"
                            about="Pilot can show it pictures."
                            checked={readsAny(reads ?? [], imageTypes)}
                            onChange={(on) => setReads(withReads(reads ?? [], imageTypes, on))}
                        />
                        <SwitchRow
                            name="Reads PDFs"
                            about="Pilot can show it PDFs of up to 20 pages."
                            checked={readsAny(reads ?? [], pdfTypes)}
                            onChange={(on) => setReads(withReads(reads ?? [], pdfTypes, on))}
                        />
                        <SwitchRow
                            name="On"
                            about={canBeOn ? "Pilot and the accounts may use it." : noPrice}
                            checked={enabled && canBeOn}
                            disabled={!canBeOn}
                            onChange={setEnabled}
                        />
                    </Switches>
                    <BuiltinTools tools={builtin ?? []} onChange={setBuiltin} />
                    <More title="Prices for long prompts" defaultOpen={tiers.length > 0}>
                        <PriceTiers tiers={tiers} onChange={setTiers} />
                    </More>
                </Fields>
                <ErrorText error={add.error ?? change.error} />
            </DialogBody>
            <DialogFooter>
                <Button type="button" variant="outline" onClick={onDone}>
                    Cancel
                </Button>
                <Button type="submit" disabled={add.isPending || change.isPending}>
                    {model ? "Save" : "Add model"}
                </Button>
            </DialogFooter>
        </form>
    )
}
