import type { Meta, StoryObj } from "@storybook/react-vite"
import { useState } from "react"
import { Pin, Bold, Italic, Code } from "lucide-react"
import {
    Label,
    Checkbox as CheckboxRoot,
    DateField as DateFieldRoot,
    Switch as SwitchRoot,
    RadioGroup as RadioGroupRoot,
    RadioGroupItem,
    Field,
    FieldLabel,
    Slider as SliderRoot,
    Select as SelectRoot,
    SelectTrigger,
    SelectValue,
    SelectContent,
    SelectItem,
    NativeSelect as NativeSelectRoot,
    NativeSelectOption,
    Input,
    FieldDescription,
    Textarea as TextareaRoot,
    FieldError,
    InputGroup as InputGroupRoot,
    InputGroupAddon,
    InputGroupInput,
    ButtonGroup as ButtonGroupRoot,
    Button,
    Toggle as ToggleRoot,
    ToggleGroup,
    ToggleGroupItem,
} from "../src"

export default { title: "Forms/Components" } satisfies Meta

export const Checkbox: StoryObj = {
    render: () => (
        <Label>
            <CheckboxRoot defaultChecked />
            Include archived items
        </Label>
    ),
}

export const Switch: StoryObj = {
    render: () => (
        <Label>
            <SwitchRoot defaultChecked />
            Show completed items
        </Label>
    ),
}

export const RadioGroup: StoryObj = {
    render: () => (
        <RadioGroupRoot defaultValue="board" aria-label="Default view">
            {["Board", "List", "Calendar"].map((view) => (
                <Label key={view}>
                    <RadioGroupItem value={view.toLowerCase()} />
                    {view}
                </Label>
            ))}
        </RadioGroupRoot>
    ),
}

export const Slider: StoryObj = {
    render: () => (
        <Field>
            <FieldLabel>Weekly capacity</FieldLabel>
            <SliderRoot aria-label="Weekly capacity" defaultValue={[32]} max={50} />
        </Field>
    ),
}

export const Select: StoryObj = {
    render: () => (
        <SelectRoot defaultValue="High">
            <SelectTrigger aria-label="Priority">
                <SelectValue />
            </SelectTrigger>
            <SelectContent>
                {["High", "Medium", "Low"].map((p) => (
                    <SelectItem value={p} key={p}>
                        {p}
                    </SelectItem>
                ))}
            </SelectContent>
        </SelectRoot>
    ),
}

export const NativeSelect: StoryObj = {
    render: () => (
        <NativeSelectRoot aria-label="Role">
            <NativeSelectOption>Member</NativeSelectOption>
            <NativeSelectOption>Viewer</NativeSelectOption>
        </NativeSelectRoot>
    ),
}

function DatePicking() {
    const [day, setDay] = useState("2027-01-04")
    return (
        <div className="grid w-60 gap-2">
            <DateFieldRoot label="Due date" value={day} onValueChange={setDay} />
            <DateFieldRoot label="Start date" placeholder="No start" onValueChange={() => {}} />
        </div>
    )
}

export const DateField: StoryObj = { render: () => <DatePicking /> }

export const FileInput: StoryObj = {
    render: () => (
        <Field>
            <FieldLabel htmlFor="file">Attachments</FieldLabel>
            <Input multiple type="file" id="file" />
            <FieldDescription>Preview only. Files stay on this device.</FieldDescription>
        </Field>
    ),
}

export const Textarea: StoryObj = {
    render: () => (
        <Field>
            <FieldLabel htmlFor="summary">Summary</FieldLabel>
            <TextareaRoot id="summary" placeholder="Describe the change…" />
        </Field>
    ),
}

export const FieldValidation: StoryObj = {
    render: () => (
        <Field data-invalid>
            <FieldLabel htmlFor="key">Project key</FieldLabel>
            <Input id="key" defaultValue="1" aria-invalid aria-describedby="key-error" />
            <FieldError id="key-error">Start with a letter.</FieldError>
        </Field>
    ),
}

export const InputGroup: StoryObj = {
    render: () => (
        <InputGroupRoot>
            <InputGroupAddon>https://</InputGroupAddon>
            <InputGroupInput aria-label="Repository" placeholder="example.org/project" />
        </InputGroupRoot>
    ),
}

export const ButtonGroup: StoryObj = {
    render: () => (
        <ButtonGroupRoot>
            <Button variant="outline" disabled>
                Back
            </Button>
            <Button disabled>Forward</Button>
        </ButtonGroupRoot>
    ),
}

export const Toggle: StoryObj = {
    render: () => (
        <ToggleRoot aria-label="Pin page" variant="outline">
            <Pin />
            Pin page
        </ToggleRoot>
    ),
}

export const FormattingToolbar: StoryObj = {
    render: () => (
        <ToggleGroup multiple variant="outline" aria-label="Text formatting">
            <ToggleGroupItem value="bold" aria-label="Bold">
                <Bold />
            </ToggleGroupItem>
            <ToggleGroupItem value="italic" aria-label="Italic">
                <Italic />
            </ToggleGroupItem>
            <ToggleGroupItem value="code" aria-label="Code">
                <Code />
            </ToggleGroupItem>
        </ToggleGroup>
    ),
}
